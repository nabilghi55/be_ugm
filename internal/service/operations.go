package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"samplegadai-backend/internal/dto"
	"samplegadai-backend/internal/model"
	"samplegadai-backend/internal/notification"
	"samplegadai-backend/internal/storage"

	"github.com/google/uuid"
)

var pawnMediaTypes = map[string]bool{"KTP": true, "HOLDING_FORM": true, "ITEM": true, "VIDEO": true}

// AddPawnMedia records evidence for a pawn. Videos are forwarded to Telegram in the background when a bot is configured.
func (s *Service) AddPawnMedia(ctx context.Context, pawnID uuid.UUID, req dto.AddPawnMediaRequest, actorID uuid.UUID, ip string) (*model.PawnMedia, error) {
	mediaType := strings.ToUpper(strings.TrimSpace(req.MediaType))
	if !pawnMediaTypes[mediaType] {
		return nil, errors.New("jenis media tidak dikenal")
	}
	if !strings.HasPrefix(req.ObjectKey, "pawn-media/") {
		return nil, errors.New("file harus diunggah ke folder pawn-media")
	}
	pawn, err := s.repo.GetPawnTransactionByID(ctx, pawnID)
	if err != nil {
		return nil, errors.New("transaksi gadai tidak ditemukan")
	}

	media := &model.PawnMedia{
		PawnTransactionID: pawn.ID,
		MediaType:         mediaType,
		ObjectKey:         req.ObjectKey,
		CreatedBy:         &actorID,
		CreatedAt:         time.Now(),
	}
	if err := s.repo.DB().WithContext(ctx).Create(media).Error; err != nil {
		return nil, err
	}
	s.LogAudit(ctx, &actorID, "ADD_MEDIA", "PAWN_TRANSACTION", pawn.ID.String(), nil, media, ip)

	if mediaType == "VIDEO" {
		go s.forwardVideoToTelegram(pawn, media)
	}
	return media, nil
}

func (s *Service) forwardVideoToTelegram(pawn *model.PawnTransaction, media *model.PawnMedia) {
	tg := notification.NewTelegram(s.cfg.TelegramBotToken, s.cfg.TelegramChatID)
	if !tg.Enabled() {
		return
	}
	disk, ok := s.storage.(*storage.DiskStorage)
	if !ok {
		log.Println("[telegram] video forwarding needs STORAGE_DRIVER=disk")
		return
	}
	path, err := disk.Path(media.ObjectKey)
	if err != nil {
		return
	}

	customer, item := "-", "-"
	if pawn.Customer != nil {
		customer = pawn.Customer.FullName
	}
	if pawn.Appraisal != nil && pawn.Appraisal.Asset != nil {
		a := pawn.Appraisal.Asset
		item = strings.TrimSpace(a.Brand + " " + a.Model)
	}
	branch := "-"
	if pawn.Branch != nil {
		branch = pawn.Branch.Name
	}
	caption := fmt.Sprintf("Video gadai %s\nNasabah: %s\nBarang: %s\nPinjaman: Rp %s\nJatuh tempo: %s\nCabang: %s",
		pawn.PawnNumber, customer, item, rupiah(pawn.PrincipalAmount), pawn.DueDate.Format("02-01-2006"), branch)

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	if err := tg.SendVideo(ctx, path, caption); err != nil {
		log.Printf("[telegram] gagal kirim video %s: %v", pawn.PawnNumber, err)
		return
	}
	now := time.Now()
	s.repo.DB().Model(&model.PawnMedia{}).Where("id = ?", media.ID).Update("telegram_sent_at", now)
}

func rupiah(v int64) string {
	str := fmt.Sprintf("%d", v)
	var b strings.Builder
	for i, c := range str {
		if i > 0 && (len(str)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return b.String()
}

var userRoles = map[string]bool{"SUPER_ADMIN": true, "ADMIN": true, "MANAGER": true, "APPRAISER": true, "CASHIER": true}

// GetRecap aggregates disbursements and payments per day for the rekapan page (dates inclusive, local time).
func (s *Service) GetRecap(ctx context.Context, fromStr, toStr string) (*dto.RecapResponse, error) {
	now := time.Now()
	from, err := time.ParseInLocation("2006-01-02", fromStr, time.Local)
	if err != nil {
		from = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	}
	to, err := time.ParseInLocation("2006-01-02", toStr, time.Local)
	if err != nil {
		to = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	}
	if to.Before(from) {
		from, to = to, from
	}
	if to.Sub(from) > 366*24*time.Hour {
		return nil, errors.New("rentang tanggal maksimal 1 tahun")
	}
	end := to.AddDate(0, 0, 1)

	days := map[string]*dto.RecapDay{}
	day := func(t time.Time) *dto.RecapDay {
		key := t.In(time.Local).Format("2006-01-02")
		if days[key] == nil {
			days[key] = &dto.RecapDay{Date: key}
		}
		return days[key]
	}

	var disb []model.Disbursement
	if err := s.repo.DB().WithContext(ctx).Where("processed_at >= ? AND processed_at < ?", from, end).Find(&disb).Error; err != nil {
		return nil, err
	}
	pawnIDs := make([]uuid.UUID, 0, len(disb))
	for _, d := range disb {
		pawnIDs = append(pawnIDs, d.PawnTransactionID)
	}
	fees := map[uuid.UUID]int64{}
	if len(pawnIDs) > 0 {
		var pawns []model.PawnTransaction
		s.repo.DB().WithContext(ctx).Select("id", "administration_fee").Where("id IN ?", pawnIDs).Find(&pawns)
		for _, p := range pawns {
			fees[p.ID] = p.AdministrationFee
		}
	}
	for _, d := range disb {
		r := day(d.ProcessedAt)
		r.NewPawns++
		r.Principal += d.Amount
		r.StorageFeeNew += fees[d.PawnTransactionID]
		r.CashOut += d.Amount - fees[d.PawnTransactionID]
	}

	var pays []model.Payment
	if err := s.repo.DB().WithContext(ctx).Where("created_at >= ? AND created_at < ?", from, end).Find(&pays).Error; err != nil {
		return nil, err
	}
	for _, p := range pays {
		r := day(p.CreatedAt)
		r.CashIn += p.TotalAmount
		switch p.PaymentType {
		case "EXTENSION_PAYMENT":
			r.Extensions++
			r.StorageFeeExt += p.AdminPaid
			r.OtherIncome += p.TotalAmount - p.AdminPaid
		case "FULL_PAYOFF":
			r.Payoffs++
			r.PrincipalBack += p.PrincipalPaid
			r.OtherIncome += p.TotalAmount - p.PrincipalPaid
		default:
			r.PrincipalBack += p.PrincipalPaid
			r.OtherIncome += p.TotalAmount - p.PrincipalPaid
		}
	}

	res := &dto.RecapResponse{From: from.Format("2006-01-02"), To: to.Format("2006-01-02"), Days: []dto.RecapDay{}}
	for _, r := range days {
		res.Days = append(res.Days, *r)
		t := &res.Totals
		t.NewPawns += r.NewPawns
		t.Principal += r.Principal
		t.StorageFeeNew += r.StorageFeeNew
		t.CashOut += r.CashOut
		t.Extensions += r.Extensions
		t.StorageFeeExt += r.StorageFeeExt
		t.Payoffs += r.Payoffs
		t.PrincipalBack += r.PrincipalBack
		t.OtherIncome += r.OtherIncome
		t.CashIn += r.CashIn
	}
	sort.Slice(res.Days, func(i, j int) bool { return res.Days[i].Date > res.Days[j].Date })
	res.Totals.Date = "TOTAL"
	return res, nil
}
