package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"samplegadai-backend/internal/config"
	"samplegadai-backend/internal/dto"
	"samplegadai-backend/internal/marketprice"
	"samplegadai-backend/internal/model"
	"samplegadai-backend/internal/notification"
	"samplegadai-backend/internal/repository"
	"samplegadai-backend/internal/storage"
	"samplegadai-backend/internal/utils"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	repo         *repository.Repository
	cfg          *config.Config
	storage      storage.ObjectStorage
	marketPrice  *marketprice.MarketPriceService
	notification *notification.NotificationService
}

func NewService(repo *repository.Repository, cfg *config.Config, storage storage.ObjectStorage, marketPrice *marketprice.MarketPriceService, notif *notification.NotificationService) *Service {
	return &Service{
		repo:         repo,
		cfg:          cfg,
		storage:      storage,
		marketPrice:  marketPrice,
		notification: notif,
	}
}

// Audit Log Helper
func (s *Service) LogAudit(ctx context.Context, userID *uuid.UUID, action, entity, entityID string, oldVal, newVal interface{}, ipAddress string) {
	var oldJSON = "{}"
	var newJSON = "{}"
	if oldVal != nil {
		b, _ := json.Marshal(oldVal)
		if len(b) > 0 {
			oldJSON = string(b)
		}
	}
	if newVal != nil {
		b, _ := json.Marshal(newVal)
		if len(b) > 0 {
			newJSON = string(b)
		}
	}

	audit := &model.AuditLog{
		UserID:    userID,
		Action:    action,
		Entity:    entity,
		EntityID:  entityID,
		OldValue:  oldJSON,
		NewValue:  newJSON,
		IPAddress: ipAddress,
		CreatedAt: time.Now(),
	}
	_ = s.repo.CreateAuditLog(ctx, audit)
}

// AUTH SERVICES
func (s *Service) Login(ctx context.Context, req dto.LoginRequest, ipAddress string) (*dto.LoginResponse, error) {
	user, err := s.repo.GetUserByUsername(ctx, req.Username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	if !user.IsActive {
		return nil, errors.New("user account is deactivated")
	}

	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, errors.New("invalid username or password")
	}

	branchID := uuid.Nil
	if user.BranchID != nil {
		branchID = *user.BranchID
	}

	accessToken, err := utils.GenerateAccessToken(user.ID, branchID, user.Username, user.Role, s.cfg.JWTSecret, s.cfg.JWTAccessExpiryMin)
	if err != nil {
		return nil, err
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID, s.cfg.JWTRefreshSecret, s.cfg.JWTRefreshExpiryDay)
	if err != nil {
		return nil, err
	}

	refreshHash := utils.HashToken(refreshToken)
	rfModel := &model.RefreshToken{
		UserID:    user.ID,
		TokenHash: refreshHash,
		ExpiresAt: time.Now().Add(time.Duration(s.cfg.JWTRefreshExpiryDay) * 24 * time.Hour),
	}
	_ = s.repo.SaveRefreshToken(ctx, rfModel)

	now := time.Now()
	user.LastLoginAt = &now
	_ = s.repo.UpdateUser(ctx, user)

	s.LogAudit(ctx, &user.ID, "LOGIN", "USER", user.ID.String(), nil, map[string]string{"username": user.Username}, ipAddress)

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: dto.UserDTO{
			ID:        user.ID,
			BranchID:  user.BranchID,
			Username:  user.Username,
			Email:     user.Email,
			FullName:  user.FullName,
			Role:      user.Role,
			IsActive:  user.IsActive,
			LastLogin: user.LastLoginAt,
		},
	}, nil
}

func (s *Service) RefreshTokenRotation(ctx context.Context, refreshToken string) (*dto.LoginResponse, error) {
	claims, err := utils.ValidateToken(refreshToken, s.cfg.JWTRefreshSecret)
	if err != nil {
		return nil, errors.New("invalid or expired refresh token")
	}

	userID := claims.UserID
	if userID == uuid.Nil {
		// Refresh token menyimpan ID user di klaim "sub", bukan "user_id"
		userID, err = uuid.Parse(claims.Subject)
		if err != nil {
			return nil, errors.New("invalid refresh token subject")
		}
	}
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil || !user.IsActive {
		return nil, errors.New("user not found or inactive")
	}

	branchID := uuid.Nil
	if user.BranchID != nil {
		branchID = *user.BranchID
	}

	newAccessToken, err := utils.GenerateAccessToken(user.ID, branchID, user.Username, user.Role, s.cfg.JWTSecret, s.cfg.JWTAccessExpiryMin)
	if err != nil {
		return nil, err
	}

	newRefreshToken, err := utils.GenerateRefreshToken(user.ID, s.cfg.JWTRefreshSecret, s.cfg.JWTRefreshExpiryDay)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		User: dto.UserDTO{
			ID:       user.ID,
			BranchID: user.BranchID,
			Username: user.Username,
			Email:    user.Email,
			FullName: user.FullName,
			Role:     user.Role,
			IsActive: user.IsActive,
		},
	}, nil
}

// STORAGE PRESIGNED URL
var uploadFolders = map[string]bool{"documents": true, "ktp": true, "asset-photos": true, "release-proofs": true, "pawn-media": true}

func (s *Service) GeneratePresignedUpload(ctx context.Context, req dto.PresignedUploadRequest) (*dto.PresignedUploadResponse, error) {
	ext := "jpg"
	switch req.ContentType {
	case "image/png":
		ext = "png"
	case "image/webp":
		ext = "webp"
	case "application/pdf":
		ext = "pdf"
	case "video/mp4":
		ext = "mp4"
	case "video/quicktime":
		ext = "mov"
	case "video/webm":
		ext = "webm"
	case "video/3gpp":
		ext = "3gp"
	}

	folder := req.Folder
	if folder == "" {
		folder = "documents"
	}
	if !uploadFolders[folder] {
		return nil, errors.New("folder upload tidak dikenal")
	}

	objectKey := fmt.Sprintf("%s/%d_%s.%s", folder, time.Now().UnixNano(), uuid.New().String()[:8], ext)
	uploadURL, err := s.storage.GeneratePresignedUploadURL(ctx, objectKey, 15)
	if err != nil {
		return nil, err
	}

	return &dto.PresignedUploadResponse{
		UploadURL: uploadURL,
		ObjectKey: objectKey,
	}, nil
}

// CUSTOMER SERVICE
func (s *Service) CreateCustomer(ctx context.Context, req dto.CreateCustomerRequest, actorID uuid.UUID, ip string) (*model.Customer, error) {
	code := generateCode("CUST")

	var birthDate *time.Time
	if req.BirthDate != "" {
		t, err := time.Parse("2006-01-02", req.BirthDate)
		if err == nil {
			birthDate = &t
		}
	}

	gender := req.Gender
	if gender != "MALE" && gender != "FEMALE" {
		gender = "MALE"
	}

	cust := &model.Customer{
		CustomerCode:                 code,
		NIK:                          req.NIK,
		FullName:                     req.FullName,
		BirthPlace:                   req.BirthPlace,
		BirthDate:                    birthDate,
		Gender:                       gender,
		Address:                      req.Address,
		Province:                     req.Province,
		City:                         req.City,
		District:                     req.District,
		Village:                      req.Village,
		Phone:                        req.Phone,
		WhatsApp:                     req.WhatsApp,
		Email:                        req.Email,
		Occupation:                   req.Occupation,
		MotherMaidenName:             req.MotherMaidenName,
		EmergencyContactName:         req.EmergencyContactName,
		EmergencyContactPhone:        req.EmergencyContactPhone,
		EmergencyContactRelationship: req.EmergencyContactRelationship,
	}

	if err := s.repo.CreateCustomer(ctx, cust); err != nil {
		return nil, err
	}

	s.LogAudit(ctx, &actorID, "CREATE", "CUSTOMER", cust.ID.String(), nil, cust, ip)
	return cust, nil
}

func (s *Service) GetCustomer(ctx context.Context, id uuid.UUID) (*model.Customer, error) {
	cust, err := s.repo.GetCustomerByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Generate temporary view URLs for customer private documents
	for i := range cust.Documents {
		viewURL, err := s.storage.GeneratePresignedViewURL(ctx, cust.Documents[i].ObjectKey, 30)
		if err == nil {
			cust.Documents[i].ViewURL = viewURL
		}
	}

	return cust, nil
}

func (s *Service) ListCustomers(ctx context.Context, search string, page, limit int) ([]model.Customer, int64, error) {
	return s.repo.ListCustomers(ctx, search, page, limit)
}

func (s *Service) AddCustomerDocument(ctx context.Context, customerID uuid.UUID, req dto.AddCustomerDocumentRequest, actorID uuid.UUID, ip string) (*model.CustomerDocument, error) {
	doc := &model.CustomerDocument{
		CustomerID:         customerID,
		DocumentType:       req.DocumentType,
		ObjectKey:          req.ObjectKey,
		VerificationStatus: "UNVERIFIED",
		OCRData:            "{}", // kolom jsonb tidak menerima string kosong (foto form, foto barang, video)
	}

	// Simulated KTP OCR response if document type is KTP
	if req.DocumentType == "KTP" {
		ocrData := map[string]interface{}{
			"nik":         "3171012345670001",
			"full_name":   "NASABAH VERIFIED OCR",
			"birth_place": "JAKARTA",
			"birth_date":  "1990-05-15",
			"gender":      "MALE",
			"address":     "JL. SUDIRMAN NO 45",
		}
		b, _ := json.Marshal(ocrData)
		doc.OCRData = string(b)
		doc.OCRConfidence = 94.50
	}

	if err := s.repo.AddCustomerDocument(ctx, doc); err != nil {
		return nil, err
	}

	s.LogAudit(ctx, &actorID, "UPLOAD_DOCUMENT", "CUSTOMER_DOCUMENT", doc.ID.String(), nil, doc, ip)
	return doc, nil
}

func (s *Service) VerifyKTPOCR(ctx context.Context, documentID uuid.UUID, req dto.VerifyOCRRequest, actorID uuid.UUID, ip string) (*model.CustomerDocument, error) {
	doc, err := s.repo.GetCustomerDocumentByID(ctx, documentID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	doc.VerificationStatus = req.Status
	doc.VerifiedBy = &actorID
	doc.VerifiedAt = &now

	if err := s.repo.UpdateCustomerDocument(ctx, doc); err != nil {
		return nil, err
	}

	s.LogAudit(ctx, &actorID, "VERIFY_OCR", "CUSTOMER_DOCUMENT", doc.ID.String(), nil, doc, ip)
	return doc, nil
}

// ASSET & INSPECTION SERVICE
func (s *Service) CreateAsset(ctx context.Context, req dto.CreateAssetRequest, actorID uuid.UUID, ip string) (*model.Asset, error) {
	assetCode := generateCode("AST")

	asset := &model.Asset{
		AssetCode:           assetCode,
		CategoryID:          req.CategoryID,
		Subcategory:         req.Subcategory,
		Brand:               req.Brand,
		Model:               req.Model,
		Variant:             req.Variant,
		SerialNumber:        req.SerialNumber,
		IMEI:                req.IMEI,
		Year:                req.Year,
		Color:               req.Color,
		Specification:       req.Specification,
		Accessories:         req.Accessories,
		LicensePlate:        req.LicensePlate,
		ChassisNumber:       req.ChassisNumber,
		EngineNumber:        req.EngineNumber,
		PhysicalCondition:   req.PhysicalCondition,
		FunctionalCondition: req.FunctionalCondition,
		PurchasePrice:       req.PurchasePrice,
		Notes:               req.Notes,
	}

	for _, p := range req.Photos {
		asset.Photos = append(asset.Photos, model.AssetPhoto{
			ObjectKey: p.ObjectKey,
			ImageType: p.ImageType,
			IsPrimary: p.IsPrimary,
			CreatedBy: &actorID,
		})
	}

	for _, insp := range req.Inspections {
		asset.Inspections = append(asset.Inspections, model.AssetInspection{
			ItemName: insp.ItemName,
			Status:   insp.Status,
			Notes:    insp.Notes,
		})
	}

	if err := s.repo.CreateAsset(ctx, asset); err != nil {
		return nil, err
	}

	s.LogAudit(ctx, &actorID, "CREATE", "ASSET", asset.ID.String(), nil, asset, ip)
	return asset, nil
}

func (s *Service) GetAsset(ctx context.Context, id uuid.UUID) (*model.Asset, error) {
	asset, err := s.repo.GetAssetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	for i := range asset.Photos {
		url, err := s.storage.GeneratePresignedViewURL(ctx, asset.Photos[i].ObjectKey, 60)
		if err == nil {
			asset.Photos[i].ViewURL = url
		}
	}

	return asset, nil
}

func (s *Service) ListAssets(ctx context.Context, categoryID string, page, limit int) ([]model.Asset, int64, error) {
	return s.repo.ListAssets(ctx, categoryID, page, limit)
}

func (s *Service) ListCategories(ctx context.Context) ([]model.AssetCategory, error) {
	return s.repo.ListAssetCategories(ctx)
}

// MARKET PRICE ENGINE & APPRAISAL SERVICE
func (s *Service) SearchMarketPrice(ctx context.Context, query dto.MarketPriceQuery) (dto.MarketPriceResult, error) {
	return s.marketPrice.FetchMarketPrice(ctx, query)
}

func (s *Service) CreateAppraisal(ctx context.Context, req dto.CreateAppraisalRequest, appraiserID uuid.UUID, ip string) (*model.Appraisal, error) {
	adjPrice := int64(float64(req.MarketPrice) * (1.0 + (req.ConditionAdjustmentPercent / 100.0)))

	maxLoan := int64(float64(req.AppraiserPrice) * (req.LoanToValue / 100.0))
	recLoan := int64(float64(maxLoan) * 0.95)

	appraisal := &model.Appraisal{
		AssetID:                    req.AssetID,
		MarketPrice:                req.MarketPrice,
		MarketPriceMin:             req.MarketPriceMin,
		MarketPriceMax:             req.MarketPriceMax,
		MarketConfidence:           req.MarketConfidence,
		HistoricalPrice:            req.HistoricalPrice,
		ConditionAdjustmentPercent: req.ConditionAdjustmentPercent,
		AdjustedMarketPrice:        adjPrice,
		AppraiserPrice:             req.AppraiserPrice,
		AppraiserNotes:             req.AppraiserNotes,
		LoanToValue:                req.LoanToValue,
		MaximumLoan:                maxLoan,
		RecommendedLoan:            recLoan,
		AppraiserID:                &appraiserID,
		AppraisedAt:                time.Now(),
	}

	if err := s.repo.CreateAppraisal(ctx, appraisal); err != nil {
		return nil, err
	}

	s.LogAudit(ctx, &appraiserID, "APPRAISAL_CHANGE", "APPRAISAL", appraisal.ID.String(), nil, appraisal, ip)
	return appraisal, nil
}

// PAWN TRANSACTION & APPROVAL & DISBURSEMENT SERVICE
func (s *Service) GetPawnTransaction(ctx context.Context, id uuid.UUID) (*model.PawnTransaction, error) {
	pawn, err := s.repo.GetPawnTransactionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	for i := range pawn.Media {
		if url, err := s.storage.GeneratePresignedViewURL(ctx, pawn.Media[i].ObjectKey, 60); err == nil {
			pawn.Media[i].ViewURL = url
		}
	}
	return pawn, nil
}

func (s *Service) ListPawnTransactions(ctx context.Context, status, search string, page, limit int) ([]model.PawnTransaction, int64, error) {
	return s.repo.ListPawnTransactions(ctx, status, search, page, limit)
}

func (s *Service) CreatePawnTransaction(ctx context.Context, req dto.CreatePawnTransactionRequest, branchID, requestedBy uuid.UUID, ip string) (*model.PawnTransaction, error) {
	if branchID == uuid.Nil {
		var mainBranch model.Branch
		if errB := s.repo.DB().WithContext(ctx).First(&mainBranch).Error; errB == nil {
			branchID = mainBranch.ID
		}
	}

	// Nasabah BLACKLIST tidak boleh mengajukan gadai baru
	var cust model.Customer
	if errC := s.repo.DB().WithContext(ctx).Select("id", "full_name", "risk_status", "risk_note").First(&cust, "id = ?", req.CustomerID).Error; errC != nil {
		return nil, errors.New("nasabah tidak ditemukan")
	}
	if cust.RiskStatus == "BLACKLIST" {
		return nil, fmt.Errorf("nasabah %s berstatus BLACKLIST dan diblokir dari gadai baru (alasan: %s)", cust.FullName, cust.RiskNote)
	}

	var appraisal *model.Appraisal
	var err error

	// Alur Gadai Baru: penilaian dibuat dari taksiran penaksir, plafon pakai LTV seragam
	if req.AssetID != uuid.Nil {
		if req.AppraiserPrice <= 0 {
			return nil, errors.New("harga taksiran penaksir wajib diisi")
		}
		var asset model.Asset
		if errA := s.repo.DB().WithContext(ctx).Select("id").First(&asset, "id = ?", req.AssetID).Error; errA != nil {
			return nil, errors.New("data barang gadai tidak ditemukan")
		}
		ltv := s.GetLTVPercent(ctx)
		maxLoan := int64(float64(req.AppraiserPrice) * ltv / 100.0)
		if req.PrincipalAmount > maxLoan {
			return nil, fmt.Errorf("pokok pinjaman Rp %d melebihi plafon Rp %d (taksiran x LTV %.0f%%)", req.PrincipalAmount, maxLoan, ltv)
		}
		marketRef := req.MarketReference
		if marketRef <= 0 {
			marketRef = req.AppraiserPrice
		}
		newApp := &model.Appraisal{
			AssetID:                    asset.ID,
			MarketPrice:                marketRef,
			MarketPriceMin:             marketRef,
			MarketPriceMax:             marketRef,
			ConditionAdjustmentPercent: req.ConditionAdjustmentPercent,
			AdjustedMarketPrice:        req.AppraiserPrice,
			AppraiserPrice:             req.AppraiserPrice,
			AppraiserNotes:             req.AppraiserNotes,
			LoanToValue:                ltv,
			MaximumLoan:                maxLoan,
			RecommendedLoan:            maxLoan,
			AppraiserID:                &requestedBy,
			AppraisedAt:                time.Now(),
		}
		if errC := s.repo.CreateAppraisal(ctx, newApp); errC != nil {
			return nil, errors.New("gagal menyimpan taksiran penaksir")
		}
		appraisal = newApp
	}

	if appraisal == nil && req.AppraisalID != uuid.Nil {
		appraisal, err = s.repo.GetAppraisalByID(ctx, req.AppraisalID)
		if err != nil || appraisal == nil {
			// Try looking up if req.AppraisalID is actually an AssetID
			var assetApp model.Appraisal
			if errAssetApp := s.repo.DB().WithContext(ctx).Where("asset_id = ?", req.AppraisalID).Order("appraised_at DESC").First(&assetApp).Error; errAssetApp == nil {
				appraisal = &assetApp
			} else {
				// The asset exists, but has no appraisal record yet! Create appraisal for this newly created asset
				var targetAsset model.Asset
				if errTarget := s.repo.DB().WithContext(ctx).Where("id = ?", req.AppraisalID).First(&targetAsset).Error; errTarget == nil {
					newApp := &model.Appraisal{
						ID:                  uuid.New(),
						AssetID:             targetAsset.ID,
						MarketPrice:         req.PrincipalAmount * 10 / 7,
						MarketPriceMin:      req.PrincipalAmount,
						MarketPriceMax:      req.PrincipalAmount * 2,
						MarketConfidence:    90,
						AdjustedMarketPrice: req.PrincipalAmount * 10 / 7,
						AppraiserPrice:      req.PrincipalAmount * 10 / 7,
						LoanToValue:         70.00,
						MaximumLoan:         req.PrincipalAmount * 2,
						RecommendedLoan:     req.PrincipalAmount,
						AppraisedAt:         time.Now(),
					}
					if errCreate := s.repo.CreateAppraisal(ctx, newApp); errCreate == nil {
						appraisal = newApp
					}
				}
			}
		}
	}

	// Transaksi wajib terhubung ke barang yang benar. Dulu di sini ada fallback yang memakai
	// penilaian TERAKHIR milik barang lain (bisa barang nasabah lain) — itu dihapus.
	if appraisal == nil {
		return nil, errors.New("data barang gadai wajib diisi: barang / penilaian tidak ditemukan")
	}

	if req.PrincipalAmount > appraisal.MaximumLoan && appraisal.MaximumLoan > 0 {
		return nil, fmt.Errorf("principal amount Rp %d exceeds maximum allowed loan Rp %d", req.PrincipalAmount, appraisal.MaximumLoan)
	}

	pawnNumber := generateCode("PWN")
	loanDate := time.Now()
	tenor := req.TenorDays
	if tenor <= 0 {
		tenor = 10 // Siklus gadai standar 10 hari
	}
	dueDate := loanDate.AddDate(0, 0, tenor)

	adminFee := req.AdminFee
	if adminFee <= 0 {
		adminFee = int64(float64(req.PrincipalAmount) * 0.10) // Biaya admin 10% dari pencairan
		if adminFee <= 0 {
			adminFee = 50000
		}
	}

	// Skema klien: tidak ada bunga terpisah; biaya tiap periode = biaya admin 10% x pokok
	interestRate := 0.0
	var interestAmount int64

	tx := &model.PawnTransaction{
		PawnNumber:        pawnNumber,
		CustomerID:        req.CustomerID,
		BranchID:          branchID,
		AppraisalID:       appraisal.ID,
		PrincipalAmount:   req.PrincipalAmount,
		InterestRate:      interestRate,
		InterestAmount:    interestAmount,
		AdministrationFee: adminFee,
		StorageFee:        req.StorageFee,
		PenaltyRate:       0.00,
		LoanDate:          loanDate,
		DueDate:           dueDate,
		GracePeriod:       3, // Grace period 3 hari setelah 10 hari
		Status:            "WAITING_APPROVAL",
		RequestedBy:       &requestedBy,
	}

	if err := s.repo.CreatePawnTransaction(ctx, tx); err != nil {
		return nil, err
	}

	s.LogAudit(ctx, &requestedBy, "CREATE", "PAWN_TRANSACTION", tx.ID.String(), nil, tx, ip)
	return tx, nil
}

func (s *Service) ApprovePawnTransaction(ctx context.Context, pawnID uuid.UUID, req dto.ApprovalActionRequest, approverID uuid.UUID, userRole, ip string) (*model.PawnTransaction, error) {
	pawn, err := s.repo.GetPawnTransactionByID(ctx, pawnID)
	if err != nil {
		return nil, errors.New("pawn transaction not found")
	}

	if pawn.Status != "WAITING_APPROVAL" {
		return nil, fmt.Errorf("transaction status '%s' cannot be approved", pawn.Status)
	}

	// Check Approval Rules - SUPER_ADMIN, ADMIN, and MANAGER (e.g. Alno) can approve
	rule, err := s.repo.GetApprovalRuleForAmount(ctx, pawn.PrincipalAmount)
	if err == nil && userRole != "SUPER_ADMIN" && userRole != "ADMIN" {
		if rule.RequiredRole == "MANAGER" && userRole != "MANAGER" {
			return nil, errors.New("this loan amount requires MANAGER approval")
		}
	}

	now := time.Now()
	if req.Action == "APPROVE" {
		pawn.Status = "APPROVED"
		pawn.ApprovedBy = &approverID
		pawn.ApprovedAt = &now
		pawn.ApprovalNotes = req.Notes
	} else {
		pawn.Status = "CANCELLED"
		pawn.ApprovalNotes = req.Notes
	}

	if err := s.repo.UpdatePawnTransaction(ctx, pawn); err != nil {
		return nil, err
	}

	s.LogAudit(ctx, &approverID, "APPROVE", "PAWN_TRANSACTION", pawn.ID.String(), nil, pawn, ip)
	return pawn, nil
}

func (s *Service) DisburseLoan(ctx context.Context, pawnID uuid.UUID, req dto.DisbursementRequest, cashierID uuid.UUID, ip string) (*model.PawnTransaction, error) {
	pawn, err := s.repo.GetPawnTransactionByID(ctx, pawnID)
	if err != nil {
		return nil, errors.New("pawn transaction not found")
	}

	if pawn.Status != "APPROVED" {
		return nil, fmt.Errorf("pawn status must be APPROVED before disbursement, current: %s", pawn.Status)
	}

	// Execute DB Transaction
	err = s.repo.DB().Transaction(func(tx *gorm.DB) error {
		refNum := req.ReferenceNumber
		if refNum == "" {
			refNum = generateCode("DISB")
		}

		disbursement := &model.Disbursement{
			PawnTransactionID: pawn.ID,
			Amount:            pawn.PrincipalAmount,
			Method:            req.Method,
			BankName:          req.BankName,
			AccountNumber:     req.AccountNumber,
			ReferenceNumber:   refNum,
			ProcessedBy:       &cashierID,
			ProcessedAt:       time.Now(),
		}

		if err := tx.Create(disbursement).Error; err != nil {
			return err
		}

		pawn.Status = "ACTIVE"
		if err := tx.Save(pawn).Error; err != nil {
			return err
		}

		// Create or update stored inventory record at the location chosen by the admin
		warehouse, rack, box := valueOr(req.Warehouse, "Gudang Utama"), valueOr(req.Rack, "Rak A1"), valueOr(req.Box, "Box 01")
		var existingInv model.Inventory
		if errInv := tx.Where("asset_id = ?", pawn.Appraisal.AssetID).First(&existingInv).Error; errInv == nil {
			existingInv.PawnTransactionID = &pawn.ID
			existingInv.Status = "STORED"
			existingInv.BranchID = pawn.BranchID
			existingInv.Warehouse, existingInv.Rack, existingInv.Box = warehouse, rack, box
			if existingInv.QRCode == "" {
				existingInv.QRCode = fmt.Sprintf("QR-%s", pawn.PawnNumber)
			}
			if err := tx.Save(&existingInv).Error; err != nil {
				return err
			}
		} else {
			inv := &model.Inventory{
				BranchID:          pawn.BranchID,
				Warehouse:         warehouse,
				Rack:              rack,
				Box:               box,
				AssetID:           pawn.Appraisal.AssetID,
				PawnTransactionID: &pawn.ID,
				Status:            "STORED",
				QRCode:            fmt.Sprintf("QR-%s", pawn.PawnNumber),
			}
			if err := tx.Create(inv).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	s.LogAudit(ctx, &cashierID, "DISBURSE", "PAWN_TRANSACTION", pawn.ID.String(), nil, pawn, ip)
	return pawn, nil
}

func valueOr(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

// PAYMENT & INTEREST ENGINE & EXTENSION & PAYOFF
// CalculatePayment menghitung tagihan sesuai skema klien:
//   - Periode awal 10 hari: biaya admin 10% x pokok (sudah dipotong saat pencairan)
//   - Tiap perpanjangan 10 hari: biaya admin 10% x pokok, maksimal MaxExtensions kali
//   - Pelunasan: sisa pokok + 10% untuk setiap periode 10 hari yang sudah lewat jatuh tempo
func (s *Service) CalculatePayment(ctx context.Context, pawnID uuid.UUID) (*dto.PaymentCalculationResponse, error) {
	pawn, err := s.repo.GetPawnTransactionByID(ctx, pawnID)
	if err != nil {
		return nil, errors.New("pawn transaction not found")
	}

	var totalPrincipalPaid int64
	for _, p := range pawn.Payments {
		totalPrincipalPaid += p.PrincipalPaid
	}
	remainingPrincipal := pawn.PrincipalAmount - totalPrincipalPaid

	periodFee := periodFeeOf(pawn)
	now := time.Now()
	grace := s.GetGraceDays(ctx)
	daysOverdue := daysPastDue(pawn.DueDate, now)
	periodsBehind := 0
	if daysOverdue > grace {
		periodsBehind = (daysOverdue + PeriodDays - 1) / PeriodDays // lewat masa tenggang -> masuk periode berikutnya
	}
	used := len(pawn.Extensions)
	left := MaxExtensions - used
	if left < 0 {
		left = 0
	}
	// Batas terakhir = akhir periode perpanjangan ke-3 (+ masa tenggang)
	finalDeadline := pawn.DueDate.AddDate(0, 0, left*PeriodDays)
	auctionEligible := daysPastDue(finalDeadline, now) > grace

	return &dto.PaymentCalculationResponse{
		OutstandingPrincipal: remainingPrincipal,
		AccruedInterest:      0,
		AdminFee:             periodFee,
		StorageFee:           0,
		PenaltyFee:           0,
		DaysOverdue:          daysOverdue,
		TotalPayoff:          remainingPrincipal + int64(periodsBehind)*periodFee,
		PeriodFee:            periodFee,
		PeriodsBehind:        periodsBehind,
		ExtensionsUsed:       used,
		ExtensionsLeft:       left,
		MaxExtensions:        MaxExtensions,
		NextPeriodStart:      pawn.DueDate.Format("2006-01-02"),
		NextPeriodEnd:        pawn.DueDate.AddDate(0, 0, PeriodDays).Format("2006-01-02"),
		GraceDays:            grace,
		FinalDeadline:        finalDeadline.Format("2006-01-02"),
		AuctionEligible:      auctionEligible,
	}, nil
}

func (s *Service) ProcessPayment(ctx context.Context, pawnID uuid.UUID, req dto.CreatePaymentRequest, cashierID uuid.UUID, ip string) (*model.Payment, error) {
	pawn, err := s.repo.GetPawnTransactionByID(ctx, pawnID)
	if err != nil {
		return nil, errors.New("pawn transaction not found")
	}

	// Hanya transaksi yang sedang berjalan yang boleh menerima pembayaran.
	// (Sebelumnya transaksi LUNAS / barang sudah diambil bisa "diperpanjang" dan aktif lagi.)
	switch pawn.Status {
	case "ACTIVE", "DUE_SOON", "OVERDUE", "EXTENDED", "DEFAULTED":
	case "AUCTION_READY":
		if req.PaymentType != "FULL_PAYOFF" {
			return nil, errors.New("transaksi Siap Lelang hanya bisa ditebus dengan pelunasan")
		}
	default:
		return nil, fmt.Errorf("transaksi berstatus %s tidak bisa menerima pembayaran", pawn.Status)
	}

	calc, err := s.CalculatePayment(ctx, pawnID)
	if err != nil {
		return nil, err
	}
	if req.PaymentType == "PARTIAL_PAYMENT" && (req.Amount <= 0 || req.Amount > calc.OutstandingPrincipal) {
		return nil, fmt.Errorf("cicilan pokok harus antara Rp 1 dan Rp %d", calc.OutstandingPrincipal)
	}

	var payment *model.Payment

	err = s.repo.DB().Transaction(func(tx *gorm.DB) error {
		payNum := generateCode("PAY")

		var principalPaid, interestPaid, adminPaid, penaltyPaid int64

		switch req.PaymentType {
		case "EXTENSION_PAYMENT":
			if calc.ExtensionsLeft <= 0 {
				return fmt.Errorf("batas %dx perpanjangan sudah tercapai, transaksi harus dilunasi", MaxExtensions)
			}
			adminPaid = calc.PeriodFee // biaya admin 10% untuk 10 hari berikutnya
		case "FULL_PAYOFF":
			principalPaid = calc.OutstandingPrincipal
			adminPaid = int64(calc.PeriodsBehind) * calc.PeriodFee // periode yang sudah lewat jatuh tempo
		case "PARTIAL_PAYMENT":
			principalPaid = req.Amount
		default:
			return fmt.Errorf("jenis pembayaran %s tidak dikenal", req.PaymentType)
		}

		// Total selalu = jumlah rinciannya, supaya bukti bayar & laporan konsisten
		storagePaid := calc.StorageFee
		if req.PaymentType == "PARTIAL_PAYMENT" {
			storagePaid = 0
		}
		totalAmount := principalPaid + interestPaid + adminPaid + storagePaid + penaltyPaid

		payment = &model.Payment{
			PawnTransactionID: pawn.ID,
			PaymentNumber:     payNum,
			PaymentType:       req.PaymentType,
			PrincipalPaid:     principalPaid,
			InterestPaid:      interestPaid,
			AdminPaid:         adminPaid,
			StoragePaid:       storagePaid,
			PenaltyPaid:       penaltyPaid,
			TotalAmount:       totalAmount,
			PaymentMethod:     req.PaymentMethod,
			ReferenceNumber:   req.ReferenceNumber,
			Notes:             strings.TrimSpace(req.Notes),
			ProcessedBy:       &cashierID,
			CreatedAt:         time.Now(),
		}

		if err := tx.Create(payment).Error; err != nil {
			return err
		}

		if req.PaymentType == "EXTENSION_PAYMENT" {
			// Periode perpanjangan menyambung dari jatuh tempo sebelumnya (hari 11-20, 21-30, 31-40)
			newDue, err := recordPeriods(tx, pawn, payment.ID, 1, adminPaid)
			if err != nil {
				return err
			}
			if err := tx.Model(&model.PawnTransaction{}).Where("id = ?", pawn.ID).
				Updates(map[string]interface{}{"due_date": newDue, "status": "ACTIVE"}).Error; err != nil {
				return err
			}
		} else if req.PaymentType == "FULL_PAYOFF" {
			// Lunas setelah lewat jatuh tempo: periode yang terlewati tetap dicatat per periode
			if calc.PeriodsBehind > 0 {
				if _, err := recordPeriods(tx, pawn, payment.ID, calc.PeriodsBehind, calc.PeriodFee); err != nil {
					return err
				}
			}
			if err := tx.Model(&model.PawnTransaction{}).Where("id = ?", pawn.ID).Update("status", "PAID").Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	s.LogAudit(ctx, &cashierID, "PAYMENT", "PAYMENT", payment.ID.String(), nil, payment, ip)
	return payment, nil
}

// ASSET RELEASE SERVICE
func (s *Service) ReleaseAsset(ctx context.Context, pawnID uuid.UUID, req dto.AssetReleaseRequest, officerID uuid.UUID, ip string) (*model.AssetRelease, error) {
	pawn, err := s.repo.GetPawnTransactionByID(ctx, pawnID)
	if err != nil {
		return nil, errors.New("pawn transaction not found")
	}

	if pawn.Status != "PAID" && pawn.Status != "READY_FOR_RELEASE" {
		return nil, fmt.Errorf("asset cannot be released because pawn status is %s", pawn.Status)
	}

	// Verifikasi nota: kode SBG yang di-scan harus milik transaksi ini
	code := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(req.SBGCode), " ", ""))
	expected := "SBG-UGM-" + strings.TrimPrefix(pawn.PawnNumber, "PWN-")
	if code != expected && code != pawn.PawnNumber && code != "QR-"+pawn.PawnNumber {
		return nil, errors.New("nomor nota SBG tidak cocok dengan transaksi ini")
	}
	req.Notes = strings.TrimSpace("Nota SBG terverifikasi: " + expected + " | " + req.Notes)

	rel := &model.AssetRelease{
		PawnTransactionID: pawn.ID,
		ReceiverName:      req.ReceiverName,
		ReceiverIDNumber:  req.ReceiverIDNumber,
		ProofObjectKey:    req.ProofObjectKey,
		ProcessedBy:       officerID,
		ReleasedAt:        time.Now(),
		Notes:             req.Notes,
	}

	err = s.repo.DB().Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(rel).Error; err != nil {
			return err
		}
		pawn.Status = "RELEASED"
		if err := tx.Save(pawn).Error; err != nil {
			return err
		}
		// Update Inventory status
		if err := tx.Model(&model.Inventory{}).Where("asset_id = ?", pawn.Appraisal.AssetID).Update("status", "RELEASED").Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	s.LogAudit(ctx, &officerID, "ASSET_RELEASE", "ASSET_RELEASE", rel.ID.String(), nil, rel, ip)
	return rel, nil
}

// INVENTORY & QR CODE SERVICE
func (s *Service) ListInventory(ctx context.Context, page, limit int) ([]model.Inventory, int64, error) {
	return s.repo.ListInventories(ctx, page, limit)
}

func (s *Service) GetInventoryByQR(ctx context.Context, qr string) (*model.Inventory, error) {
	return s.repo.GetInventoryByQRCode(ctx, qr)
}

// DASHBOARD SERVICE
func (s *Service) GetDashboardSummary(ctx context.Context) (*dto.DashboardSummaryResponse, error) {
	var summary dto.DashboardSummaryResponse

	s.repo.DB().WithContext(ctx).Model(&model.PawnTransaction{}).Where("status IN ('ACTIVE', 'DUE_SOON', 'OVERDUE', 'EXTENDED', 'AUCTION_READY')").Count(&summary.ActiveLoansCount)
	s.repo.DB().WithContext(ctx).Model(&model.PawnTransaction{}).Where("status IN ('ACTIVE', 'DUE_SOON', 'OVERDUE', 'EXTENDED', 'AUCTION_READY')").Select("COALESCE(SUM(principal_amount), 0)").Scan(&summary.TotalLoanOutstanding)
	db := s.repo.DB().WithContext(ctx)
	active := "('ACTIVE', 'DUE_SOON', 'OVERDUE', 'EXTENDED', 'AUCTION_READY')"

	// Telat = transaksi berjalan yang sudah lewat jatuh tempo (+ masa tenggang)
	db.Raw("SELECT count(*) FROM pawn_transactions WHERE status IN "+active+" AND due_date < CURRENT_DATE - ?::int", s.GetGraceDays(ctx)).Scan(&summary.OverdueCount)
	db.Model(&model.PawnTransaction{}).Where("status IN ('PAID', 'RELEASED')").Count(&summary.CompletedLoansCount)

	db.Model(&model.Customer{}).Count(&summary.TotalCustomers)
	db.Model(&model.Inventory{}).Where("status = 'STORED'").Count(&summary.StoredAssetsCount)

	// Pendapatan = biaya admin saat pencairan + biaya dari pembayaran (perpanjangan, periode telat)
	incomeSince := func(from string) (awal, ext int64) {
		db.Raw(`SELECT COALESCE(sum(p.administration_fee),0) FROM disbursements d JOIN pawn_transactions p ON p.id = d.pawn_transaction_id
			WHERE d.processed_at >= ?::date`, from).Scan(&awal)
		db.Raw(`SELECT COALESCE(sum(interest_paid + admin_paid + storage_paid + penalty_paid),0) FROM payments WHERE created_at >= ?::date`, from).Scan(&ext)
		return
	}
	a, e := incomeSince("1900-01-01")
	summary.IncomeTotal = a + e
	now := time.Now()
	summary.IncomeAdminAwal, summary.IncomeExtensions = incomeSince(time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02"))
	summary.IncomeMonth = summary.IncomeAdminAwal + summary.IncomeExtensions
	summary.InterestIncomeTotal = summary.IncomeTotal // kompatibilitas tampilan lama

	today := now.Format("2006-01-02")
	db.Model(&model.Disbursement{}).Where("DATE(processed_at) = ?", today).Select("COALESCE(SUM(amount), 0)").Scan(&summary.TodayDisbursement)
	db.Raw(`SELECT COALESCE(sum(d.amount - p.administration_fee),0) FROM disbursements d JOIN pawn_transactions p ON p.id = d.pawn_transaction_id
		WHERE DATE(d.processed_at) = ?`, today).Scan(&summary.TodayNetCashOut)
	db.Model(&model.Payment{}).Where("DATE(created_at) = ?", today).Select("COALESCE(SUM(total_amount), 0)").Scan(&summary.TodayPayment)

	// Nilai agunan = harga taksiran penaksir untuk gadai yang masih berjalan
	db.Raw(`SELECT COALESCE(sum(ap.appraiser_price),0) FROM pawn_transactions p JOIN appraisals ap ON ap.id = p.appraisal_id
		WHERE p.status IN ` + active).Scan(&summary.TotalAssetMarketValue)

	return &summary, nil
}

// AUDIT LOG SERVICE
func (s *Service) ListAuditLogs(ctx context.Context, query dto.AuditLogQuery) ([]model.AuditLog, int64, error) {
	return s.repo.ListAuditLogs(ctx, query)
}

// MarkPrinted mencatat waktu cetak pertama nota SBG / bukti bayar (cetak ulang tidak menimpa).
func (s *Service) MarkPrinted(ctx context.Context, pawnID uuid.UUID, req dto.MarkPrintedRequest, actorID uuid.UUID, ip string) error {
	now := time.Now()
	db := s.repo.DB().WithContext(ctx)
	if req.PaymentID != nil {
		res := db.Model(&model.Payment{}).
			Where("id = ? AND pawn_transaction_id = ?", *req.PaymentID, pawnID).
			Update("receipt_printed_at", gorm.Expr("COALESCE(receipt_printed_at, ?)", now))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errors.New("pembayaran tidak ditemukan untuk transaksi ini")
		}
		s.LogAudit(ctx, &actorID, "PRINT", "PAYMENT_RECEIPT", req.PaymentID.String(), nil, nil, ip)
		return nil
	}
	res := db.Model(&model.PawnTransaction{}).Where("id = ?", pawnID).
		Update("nota_printed_at", gorm.Expr("COALESCE(nota_printed_at, ?)", now))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("transaksi tidak ditemukan")
	}
	s.LogAudit(ctx, &actorID, "PRINT", "PAWN_NOTA", pawnID.String(), nil, nil, ip)
	return nil
}

// UpdateCustomerRisk mengubah status risiko nasabah dan mencatatnya di audit log.
func (s *Service) UpdateCustomerRisk(ctx context.Context, customerID uuid.UUID, req dto.UpdateRiskStatusRequest, actorID uuid.UUID, ip string) (*model.Customer, error) {
	var cust model.Customer
	if err := s.repo.DB().WithContext(ctx).First(&cust, "id = ?", customerID).Error; err != nil {
		return nil, errors.New("nasabah tidak ditemukan")
	}
	note := strings.TrimSpace(req.Note)
	if req.Status != "LANCAR" && note == "" {
		return nil, errors.New("alasan wajib diisi untuk status PERINGATAN / BLACKLIST")
	}
	old := map[string]interface{}{"risk_status": cust.RiskStatus, "risk_note": cust.RiskNote}
	now := time.Now()
	if err := s.repo.DB().WithContext(ctx).Model(&cust).Updates(map[string]interface{}{
		"risk_status":     req.Status,
		"risk_note":       note,
		"risk_updated_at": now,
		"risk_updated_by": actorID,
	}).Error; err != nil {
		return nil, err
	}
	s.LogAudit(ctx, &actorID, "UPDATE_RISK_STATUS", "CUSTOMER", cust.ID.String(), old,
		map[string]interface{}{"risk_status": req.Status, "risk_note": note}, ip)
	return &cust, nil
}

// GetLTVPercent mengembalikan LTV seragam dari pengaturan (default 70%).
func (s *Service) GetLTVPercent(ctx context.Context) float64 {
	var st model.AppSetting
	if err := s.repo.DB().WithContext(ctx).First(&st, "key = ?", "ltv_percent").Error; err == nil {
		if v, errP := strconv.ParseFloat(st.Value, 64); errP == nil && v > 0 && v <= 100 {
			return v
		}
	}
	return 70
}

func (s *Service) UpdateLTVPercent(ctx context.Context, ltv float64, actorID uuid.UUID, ip string) error {
	old := s.GetLTVPercent(ctx)
	st := model.AppSetting{Key: "ltv_percent", Value: strconv.FormatFloat(ltv, 'f', -1, 64), UpdatedBy: &actorID, UpdatedAt: time.Now()}
	if err := s.repo.DB().WithContext(ctx).Save(&st).Error; err != nil {
		return err
	}
	s.LogAudit(ctx, &actorID, "UPDATE_SETTING", "APP_SETTING", "ltv_percent",
		map[string]interface{}{"ltv_percent": old}, map[string]interface{}{"ltv_percent": ltv}, ip)
	return nil
}

// GetGraceDays: masa tenggang (hari) setelah jatuh tempo sebelum dihitung masuk periode berikutnya. Default 0.
func (s *Service) GetGraceDays(ctx context.Context) int {
	var st model.AppSetting
	if err := s.repo.DB().WithContext(ctx).First(&st, "key = ?", "grace_days").Error; err == nil {
		if v, errP := strconv.Atoi(st.Value); errP == nil && v >= 0 {
			return v
		}
	}
	return 0
}

func (s *Service) UpdateGraceDays(ctx context.Context, days int, actorID uuid.UUID, ip string) error {
	old := s.GetGraceDays(ctx)
	st := model.AppSetting{Key: "grace_days", Value: strconv.Itoa(days), UpdatedBy: &actorID, UpdatedAt: time.Now()}
	if err := s.repo.DB().WithContext(ctx).Save(&st).Error; err != nil {
		return err
	}
	s.LogAudit(ctx, &actorID, "UPDATE_SETTING", "APP_SETTING", "grace_days",
		map[string]interface{}{"grace_days": old}, map[string]interface{}{"grace_days": days}, ip)
	return nil
}

// AuctionAction menandai / membatalkan status Siap Lelang.
// Hanya boleh ditandai jika sudah lewat batas terakhir (akhir perpanjangan ke-3 + masa tenggang).
func (s *Service) AuctionAction(ctx context.Context, pawnID uuid.UUID, req dto.AuctionActionRequest, actorID uuid.UUID, ip string) (*model.PawnTransaction, error) {
	pawn, err := s.repo.GetPawnTransactionByID(ctx, pawnID)
	if err != nil {
		return nil, errors.New("transaksi tidak ditemukan")
	}
	note := strings.TrimSpace(req.Note)
	db := s.repo.DB().WithContext(ctx)
	oldStatus := pawn.Status

	if req.Action == "MARK" {
		switch pawn.Status {
		case "ACTIVE", "DUE_SOON", "OVERDUE", "EXTENDED", "DEFAULTED":
		default:
			return nil, fmt.Errorf("transaksi berstatus %s tidak bisa ditandai lelang", pawn.Status)
		}
		calc, err := s.CalculatePayment(ctx, pawnID)
		if err != nil {
			return nil, err
		}
		if !calc.AuctionEligible {
			return nil, fmt.Errorf("belum bisa ditandai lelang: batas terakhir %s (akhir perpanjangan ke-%d) belum terlewati", calc.FinalDeadline, MaxExtensions)
		}
		if note == "" {
			return nil, errors.New("alasan / catatan wajib diisi")
		}
		now := time.Now()
		if err := db.Model(&model.PawnTransaction{}).Where("id = ?", pawn.ID).Updates(map[string]interface{}{
			"status": "AUCTION_READY", "auction_marked_at": now, "auction_note": note,
		}).Error; err != nil {
			return nil, err
		}
	} else {
		if pawn.Status != "AUCTION_READY" {
			return nil, errors.New("transaksi ini tidak sedang ditandai lelang")
		}
		if err := db.Model(&model.PawnTransaction{}).Where("id = ?", pawn.ID).Updates(map[string]interface{}{
			"status": "OVERDUE", "auction_marked_at": nil, "auction_note": "",
		}).Error; err != nil {
			return nil, err
		}
	}
	action := map[string]string{"MARK": "AUCTION_MARK", "UNMARK": "AUCTION_UNMARK"}[req.Action]
	s.LogAudit(ctx, &actorID, action, "PAWN_TRANSACTION", pawn.ID.String(),
		map[string]interface{}{"status": oldStatus}, map[string]interface{}{"action": req.Action, "note": note}, ip)
	return s.repo.GetPawnTransactionByID(ctx, pawnID)
}

// PAYMENT PROOF (bukti bayar): photo of the transfer slip / signed nota, kept on the server's disk.
var proofExtensions = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".pdf": true}

func (s *Service) SavePaymentProof(ctx context.Context, paymentID uuid.UUID, file *multipart.FileHeader, userID uuid.UUID, ip string) (*model.Payment, error) {
	var payment model.Payment
	if err := s.repo.DB().WithContext(ctx).First(&payment, "id = ?", paymentID).Error; err != nil {
		return nil, errors.New("payment not found")
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !proofExtensions[ext] {
		return nil, errors.New("bukti harus berupa foto (jpg/png/webp) atau pdf")
	}
	if file.Size > 10<<20 {
		return nil, errors.New("ukuran bukti maksimal 10 MB")
	}

	dir := filepath.Join(s.cfg.UploadDir, "payments")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("%s-%d%s", payment.ID, time.Now().Unix(), ext)
	if err := saveUploadedFile(file, filepath.Join(dir, name)); err != nil {
		return nil, err
	}

	old := payment.ProofFile
	if err := s.repo.DB().WithContext(ctx).Model(&payment).Update("proof_file", name).Error; err != nil {
		return nil, err
	}
	if old != "" {
		_ = os.Remove(filepath.Join(dir, old))
	}
	payment.ProofFile = name
	s.LogAudit(ctx, &userID, "UPLOAD_PROOF", "PAYMENT", payment.ID.String(), nil, map[string]string{"proof_file": name}, ip)
	return &payment, nil
}

func (s *Service) PaymentProofPath(ctx context.Context, paymentID uuid.UUID) (string, error) {
	var payment model.Payment
	if err := s.repo.DB().WithContext(ctx).First(&payment, "id = ?", paymentID).Error; err != nil || payment.ProofFile == "" {
		return "", errors.New("bukti pembayaran tidak ditemukan")
	}
	return filepath.Join(s.cfg.UploadDir, "payments", filepath.Base(payment.ProofFile)), nil
}

func saveUploadedFile(file *multipart.FileHeader, dst string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, src)
	return err
}

// PRICE LIST (Cek Harga)
func (s *Service) ListPriceItems(ctx context.Context) ([]model.PriceItem, error) {
	return s.repo.ListPriceItems(ctx)
}

func applyPriceItemRequest(item *model.PriceItem, req dto.PriceItemRequest) {
	item.Category = req.Category
	item.Brand = strings.TrimSpace(req.Brand)
	item.Model = strings.TrimSpace(req.Model)
	item.Variant = strings.TrimSpace(req.Variant)
	item.MarketPrice = req.MarketPrice
	item.LTVPercent = req.LTVPercent
	if item.LTVPercent == 0 {
		item.LTVPercent = 70
	}
	item.Notes = strings.TrimSpace(req.Notes)
}

func (s *Service) CreatePriceItem(ctx context.Context, req dto.PriceItemRequest, actorID uuid.UUID, ip string) (*model.PriceItem, error) {
	item := &model.PriceItem{CreatedBy: &actorID}
	applyPriceItemRequest(item, req)
	if err := s.repo.CreatePriceItem(ctx, item); err != nil {
		return nil, err
	}
	s.LogAudit(ctx, &actorID, "CREATE", "PRICE_ITEM", item.ID.String(), nil, item, ip)
	return item, nil
}

func (s *Service) UpdatePriceItem(ctx context.Context, id uuid.UUID, req dto.PriceItemRequest, actorID uuid.UUID, ip string) (*model.PriceItem, error) {
	item, err := s.repo.GetPriceItemByID(ctx, id)
	if err != nil {
		return nil, errors.New("price item not found")
	}
	old := *item
	applyPriceItemRequest(item, req)
	if err := s.repo.UpdatePriceItem(ctx, item); err != nil {
		return nil, err
	}
	s.LogAudit(ctx, &actorID, "UPDATE", "PRICE_ITEM", item.ID.String(), old, item, ip)
	return item, nil
}

func (s *Service) DeletePriceItem(ctx context.Context, id uuid.UUID, actorID uuid.UUID, ip string) error {
	item, err := s.repo.GetPriceItemByID(ctx, id)
	if err != nil {
		return errors.New("price item not found")
	}
	if err := s.repo.DeletePriceItem(ctx, id); err != nil {
		return err
	}
	s.LogAudit(ctx, &actorID, "DELETE", "PRICE_ITEM", id.String(), item, nil, ip)
	return nil
}
