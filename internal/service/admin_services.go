package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"samplegadai-backend/internal/dto"
	"samplegadai-backend/internal/model"
	"samplegadai-backend/internal/utils"

	"github.com/google/uuid"
)

var validRoles = map[string]bool{"SUPER_ADMIN": true, "ADMIN": true, "MANAGER": true, "APPRAISER": true, "CASHIER": true}

// Role yang boleh dibuat Manager: hanya staf di bawahnya, supaya tidak bisa membuat akun setara / di atasnya.
var managerCreatableRoles = map[string]bool{"ADMIN": true, "APPRAISER": true, "CASHIER": true}

// resolveNewUserBranch memeriksa hak pembuat akun dan menentukan cabang akun baru.
// Role & cabang pembuat dibaca dari database, bukan dari token, supaya perubahan hak langsung berlaku.
func resolveNewUserBranch(actor *model.User, role string, requested *uuid.UUID) (*uuid.UUID, error) {
	if !actor.IsActive {
		return nil, errors.New("akun Anda sudah nonaktif")
	}
	switch actor.Role {
	case "SUPER_ADMIN":
		return requested, nil
	case "MANAGER":
		if !managerCreatableRoles[role] {
			return nil, errors.New("manager hanya boleh menambah admin, penaksir, atau kasir")
		}
		if actor.BranchID == nil {
			return nil, errors.New("akun Anda belum terhubung ke cabang, hubungi owner")
		}
		if requested != nil && *requested != *actor.BranchID {
			return nil, errors.New("manager hanya boleh menambah pengguna di cabangnya sendiri")
		}
		return actor.BranchID, nil
	default:
		return nil, errors.New("Anda tidak berhak menambah pengguna")
	}
}

// ---------- Password ----------

func (s *Service) ChangePassword(ctx context.Context, userID uuid.UUID, req dto.ChangePasswordRequest, ip string) error {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return errors.New("user tidak ditemukan")
	}
	if !utils.CheckPasswordHash(req.OldPassword, user.PasswordHash) {
		return errors.New("password lama salah")
	}
	if err := validatePassword(req.NewPassword); err != nil {
		return err
	}
	hash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	if err := s.repo.DB().WithContext(ctx).Model(&model.User{}).Where("id = ?", userID).Update("password_hash", hash).Error; err != nil {
		return err
	}
	s.LogAudit(ctx, &userID, "CHANGE_PASSWORD", "USER", userID.String(), nil, nil, ip)
	return nil
}

func validatePassword(p string) error {
	if len(p) < 8 {
		return errors.New("password minimal 8 karakter")
	}
	if p == "Admin123!" {
		return errors.New("password bawaan tidak boleh dipakai lagi")
	}
	return nil
}

// ---------- Users ----------

func (s *Service) ListUsers(ctx context.Context) ([]model.User, error) {
	var users []model.User
	err := s.repo.DB().WithContext(ctx).Preload("Branch").Order("role, username").Find(&users).Error
	return users, err
}

func (s *Service) CreateUser(ctx context.Context, req dto.CreateUserRequest, actorID uuid.UUID, ip string) (*model.User, error) {
	if !validRoles[req.Role] {
		return nil, errors.New("role tidak dikenal")
	}
	actor, err := s.repo.GetUserByID(ctx, actorID)
	if err != nil {
		return nil, errors.New("user tidak ditemukan")
	}
	branchID, err := resolveNewUserBranch(actor, req.Role, req.BranchID)
	if err != nil {
		return nil, err
	}
	if err := validatePassword(req.Password); err != nil {
		return nil, err
	}
	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	u := &model.User{
		Username:     strings.ToLower(strings.TrimSpace(req.Username)),
		Email:        strings.TrimSpace(req.Email),
		FullName:     strings.TrimSpace(req.FullName),
		Role:         req.Role,
		BranchID:     branchID,
		PasswordHash: hash,
		IsActive:     true,
	}
	if u.Email == "" {
		u.Email = u.Username + "@ugm.local"
	}
	if err := s.repo.DB().WithContext(ctx).Create(u).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			return nil, errors.New("username atau email sudah dipakai")
		}
		return nil, err
	}
	s.LogAudit(ctx, &actorID, "CREATE", "USER", u.ID.String(), nil, map[string]interface{}{"username": u.Username, "role": u.Role}, ip)
	return u, nil
}

func (s *Service) UpdateUser(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest, actorID uuid.UUID, ip string) error {
	if !validRoles[req.Role] {
		return errors.New("role tidak dikenal")
	}
	if id == actorID && (!req.IsActive || req.Role != "SUPER_ADMIN") {
		return errors.New("tidak bisa menonaktifkan / menurunkan role akun sendiri")
	}
	var old model.User
	if err := s.repo.DB().WithContext(ctx).First(&old, "id = ?", id).Error; err != nil {
		return errors.New("user tidak ditemukan")
	}
	if err := s.repo.DB().WithContext(ctx).Model(&old).Updates(map[string]interface{}{
		"full_name": strings.TrimSpace(req.FullName),
		"role":      req.Role,
		"branch_id": req.BranchID,
		"is_active": req.IsActive,
	}).Error; err != nil {
		return err
	}
	s.LogAudit(ctx, &actorID, "UPDATE", "USER", id.String(),
		map[string]interface{}{"role": old.Role, "is_active": old.IsActive},
		map[string]interface{}{"role": req.Role, "is_active": req.IsActive}, ip)
	return nil
}

func (s *Service) ResetUserPassword(ctx context.Context, id uuid.UUID, newPassword string, actorID uuid.UUID, ip string) error {
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	hash, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}
	res := s.repo.DB().WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Update("password_hash", hash)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("user tidak ditemukan")
	}
	s.LogAudit(ctx, &actorID, "RESET_PASSWORD", "USER", id.String(), nil, nil, ip)
	return nil
}

// ---------- Branches & Payments ----------

func (s *Service) ListBranches(ctx context.Context) ([]dto.BranchSummary, error) {
	var rows []dto.BranchSummary
	err := s.repo.DB().WithContext(ctx).Raw(`
		SELECT b.id, b.code, b.name, b.address, b.phone, b.is_active,
		       (SELECT count(*) FROM users u WHERE u.branch_id = b.id AND u.is_active) AS staff_count,
		       (SELECT count(*) FROM pawn_transactions p WHERE p.branch_id = b.id AND p.status IN ('ACTIVE','DUE_SOON','OVERDUE','EXTENDED','AUCTION_READY')) AS active_loans,
		       (SELECT COALESCE(sum(p.principal_amount),0) FROM pawn_transactions p WHERE p.branch_id = b.id AND p.status IN ('ACTIVE','DUE_SOON','OVERDUE','EXTENDED','AUCTION_READY')) AS outstanding,
		       (SELECT count(*) FROM inventories i WHERE i.branch_id = b.id AND i.status = 'STORED') AS items_stored
		FROM branches b ORDER BY b.code`).Scan(&rows).Error
	return rows, err
}

func (s *Service) ListPayments(ctx context.Context, from, to *time.Time, page, limit int) ([]dto.PaymentRow, int64, error) {
	q := s.repo.DB().WithContext(ctx).Table("payments pay").
		Joins("JOIN pawn_transactions p ON p.id = pay.pawn_transaction_id").
		Joins("LEFT JOIN customers c ON c.id = p.customer_id")
	if from != nil {
		q = q.Where("pay.created_at >= ?", *from)
	}
	if to != nil {
		q = q.Where("pay.created_at < ?", to.AddDate(0, 0, 1))
	}
	var total int64
	q.Count(&total)
	var rows []dto.PaymentRow
	err := q.Select(`pay.id, pay.payment_number, pay.payment_type, pay.principal_paid, pay.interest_paid, pay.admin_paid,
			pay.storage_paid, pay.penalty_paid, pay.total_amount, pay.payment_method, pay.receipt_printed_at, pay.created_at,
			p.id AS pawn_id, p.pawn_number, c.full_name AS customer_name,
			COALESCE((SELECT string_agg(e.extension_number::text, ',' ORDER BY e.extension_number) FROM pawn_extensions e WHERE e.payment_id = pay.id), '') AS extension_numbers`).
		Order("pay.created_at DESC").Offset((page - 1) * limit).Limit(limit).Scan(&rows).Error
	return rows, total, err
}

// ---------- Laporan / rekap dari data asli ----------

func (s *Service) ReportSummary(ctx context.Context, from, to time.Time) (*dto.ReportSummary, error) {
	db := s.repo.DB().WithContext(ctx)
	end := to.AddDate(0, 0, 1)
	out := &dto.ReportSummary{From: from.Format("2006-01-02"), To: to.Format("2006-01-02")}

	// Per cabang: pencairan & pendapatan dalam periode, posisi saat ini
	if err := db.Raw(`
		SELECT b.code, b.name,
		  COALESCE((SELECT sum(d.amount) FROM disbursements d JOIN pawn_transactions p ON p.id=d.pawn_transaction_id
		            WHERE p.branch_id=b.id AND d.processed_at >= ? AND d.processed_at < ?),0) AS disbursed,
		  COALESCE((SELECT sum(p.administration_fee) FROM disbursements d JOIN pawn_transactions p ON p.id=d.pawn_transaction_id
		            WHERE p.branch_id=b.id AND d.processed_at >= ? AND d.processed_at < ?),0) AS admin_income,
		  COALESCE((SELECT sum(pay.interest_paid + pay.admin_paid + pay.storage_paid + pay.penalty_paid) FROM payments pay
		            JOIN pawn_transactions p ON p.id=pay.pawn_transaction_id
		            WHERE p.branch_id=b.id AND pay.created_at >= ? AND pay.created_at < ?),0) AS fee_income,
		  COALESCE((SELECT sum(p.principal_amount) FROM pawn_transactions p WHERE p.branch_id=b.id
		            AND p.status IN ('ACTIVE','DUE_SOON','OVERDUE','EXTENDED','AUCTION_READY')),0) AS outstanding,
		  (SELECT count(*) FROM inventories i WHERE i.branch_id=b.id AND i.status='STORED') AS items_stored
		FROM branches b ORDER BY b.code`, from, end, from, end, from, end).Scan(&out.Branches).Error; err != nil {
		return nil, err
	}
	for i := range out.Branches {
		b := &out.Branches[i]
		b.TotalIncome = b.AdminIncome + b.FeeIncome
		out.TotalDisbursed += b.Disbursed
		out.TotalIncome += b.TotalIncome
		out.TotalOutstanding += b.Outstanding
		out.TotalItemsStored += b.ItemsStored
	}

	// Arus kas harian (pencairan vs pembayaran masuk)
	if err := db.Raw(`
		SELECT to_char(d::date,'YYYY-MM-DD') AS day,
		  COALESCE((SELECT sum(amount) FROM disbursements WHERE processed_at::date = d::date),0) AS disbursed,
		  COALESCE((SELECT sum(total_amount) FROM payments WHERE created_at::date = d::date),0) AS collected
		FROM generate_series(?::date, ?::date, interval '1 day') d`, from, to).Scan(&out.Daily).Error; err != nil {
		return nil, err
	}

	// Pendapatan per periode 10 hari
	var awal dto.PeriodIncome
	db.Raw(`SELECT count(*) AS count, COALESCE(sum(p.administration_fee),0) AS amount
		FROM disbursements d JOIN pawn_transactions p ON p.id=d.pawn_transaction_id
		WHERE d.processed_at >= ? AND d.processed_at < ?`, from, end).Scan(&awal)
	awal.Period, awal.Label = 0, "Periode awal (admin saat pencairan)"
	out.PeriodIncome = []dto.PeriodIncome{awal}
	for k := 1; k <= MaxExtensions+1; k++ {
		var row dto.PeriodIncome
		cond := "e.extension_number = ?"
		label := fmt.Sprintf("Perpanjangan %d", k)
		if k > MaxExtensions {
			cond = "e.extension_number >= ?"
			label = fmt.Sprintf("Telat di atas %dx perpanjangan", MaxExtensions)
		}
		db.Raw(`SELECT count(*) AS count, COALESCE(sum(e.admin_fee_paid),0) AS amount FROM pawn_extensions e
			WHERE `+cond+` AND e.created_at >= ? AND e.created_at < ?`, k, from, end).Scan(&row)
		row.Period, row.Label = k, label
		if k <= MaxExtensions || row.Count > 0 {
			out.PeriodIncome = append(out.PeriodIncome, row)
		}
	}

	// Komposisi agunan aktif per kategori
	if err := db.Raw(`
		SELECT COALESCE(cat.name,'Lainnya') AS category, count(*) AS count, COALESCE(sum(p.principal_amount),0) AS principal
		FROM pawn_transactions p
		JOIN appraisals ap ON ap.id = p.appraisal_id
		JOIN assets a ON a.id = ap.asset_id
		LEFT JOIN asset_categories cat ON cat.id = a.category_id
		WHERE p.status IN ('ACTIVE','DUE_SOON','OVERDUE','EXTENDED','AUCTION_READY')
		GROUP BY cat.name ORDER BY count(*) DESC`).Scan(&out.Categories).Error; err != nil {
		return nil, err
	}
	return out, nil
}

// ParseDateRange: default 30 hari terakhir
func ParseDateRange(fromStr, toStr string) (time.Time, time.Time, error) {
	loc := time.Now().Location()
	to := time.Now()
	from := to.AddDate(0, 0, -29)
	var err error
	if toStr != "" {
		if to, err = time.ParseInLocation("2006-01-02", toStr, loc); err != nil {
			return from, to, fmt.Errorf("format tanggal 'to' harus YYYY-MM-DD")
		}
	}
	if fromStr != "" {
		if from, err = time.ParseInLocation("2006-01-02", fromStr, loc); err != nil {
			return from, to, fmt.Errorf("format tanggal 'from' harus YYYY-MM-DD")
		}
	}
	from = time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, loc)
	to = time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, loc)
	if to.Before(from) {
		return from, to, fmt.Errorf("tanggal akhir sebelum tanggal awal")
	}
	if to.Sub(from) > 366*24*time.Hour {
		return from, to, fmt.Errorf("rentang maksimal 1 tahun")
	}
	return from, to, nil
}
