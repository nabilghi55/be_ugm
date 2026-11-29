package dto

import (
	"time"

	"github.com/google/uuid"
)

// Auth DTOs
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
	User         UserDTO `json:"user"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type UserDTO struct {
	ID        uuid.UUID  `json:"id"`
	BranchID  *uuid.UUID `json:"branch_id"`
	Username  string     `json:"username"`
	Email     string     `json:"email"`
	FullName  string     `json:"full_name"`
	Role      string     `json:"role"`
	IsActive  bool       `json:"is_active"`
	LastLogin *time.Time `json:"last_login_at,omitempty"`
}

// Branch DTOs
type BranchDTO struct {
	ID       uuid.UUID `json:"id"`
	Code     string    `json:"code"`
	Name     string    `json:"name"`
	Address  string    `json:"address"`
	Phone    string    `json:"phone"`
	IsActive bool      `json:"is_active"`
}

type CreateBranchRequest struct {
	Code    string `json:"code" binding:"required"`
	Name    string `json:"name" binding:"required"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
}

// Storage Presigned URL DTOs
type PresignedUploadRequest struct {
	FileName    string `json:"file_name" binding:"required"`
	ContentType string `json:"content_type" binding:"required"`
	Folder      string `json:"folder"`
}

type PresignedUploadResponse struct {
	UploadURL string `json:"upload_url"`
	ObjectKey string `json:"object_key"`
}

// Customer DTOs
type CreateCustomerRequest struct {
	NIK                          string `json:"nik" binding:"required"`
	FullName                     string `json:"full_name" binding:"required"`
	BirthPlace                   string `json:"birth_place"`
	BirthDate                    string `json:"birth_date"` // YYYY-MM-DD
	Gender                       string `json:"gender"`
	Address                      string `json:"address"`
	Province                     string `json:"province"`
	City                         string `json:"city"`
	District                     string `json:"district"`
	Village                      string `json:"village"`
	Phone                        string `json:"phone" binding:"required"`
	WhatsApp                     string `json:"whatsapp"`
	Email                        string `json:"email"`
	Occupation                   string `json:"occupation"`
	MotherMaidenName             string `json:"mother_maiden_name"`
	EmergencyContactName         string `json:"emergency_contact_name"`
	EmergencyContactPhone        string `json:"emergency_contact_phone"`
	EmergencyContactRelationship string `json:"emergency_contact_relationship"`
}

type AddCustomerDocumentRequest struct {
	DocumentType string `json:"document_type" binding:"required"`
	ObjectKey    string `json:"object_key" binding:"required"`
}

type VerifyOCRRequest struct {
	NIK        string `json:"nik"`
	FullName   string `json:"full_name"`
	BirthPlace string `json:"birth_place"`
	BirthDate  string `json:"birth_date"`
	Gender     string `json:"gender"`
	Address    string `json:"address"`
	Status     string `json:"status" binding:"required"` // VERIFIED / REJECTED
}

// Asset DTOs
type CreateAssetRequest struct {
	CategoryID          uuid.UUID                `json:"category_id" binding:"required"`
	Subcategory         string                   `json:"subcategory"`
	Brand               string                   `json:"brand" binding:"required"`
	Model               string                   `json:"model" binding:"required"`
	Variant             string                   `json:"variant"`
	SerialNumber        string                   `json:"serial_number"`
	IMEI                string                   `json:"imei"`
	Year                int                      `json:"year"`
	Color               string                   `json:"color"`
	Specification       string                   `json:"specification"`
	Accessories         string                   `json:"accessories"`
	LicensePlate        string                   `json:"license_plate"`
	ChassisNumber       string                   `json:"chassis_number"`
	EngineNumber        string                   `json:"engine_number"`
	PhysicalCondition   string                   `json:"physical_condition" binding:"required"`
	FunctionalCondition string                   `json:"functional_condition" binding:"required"`
	PurchasePrice       int64                    `json:"purchase_price"`
	Notes               string                   `json:"notes"`
	Inspections         []InspectionItemRequest  `json:"inspections"`
	Photos              []AssetPhotoInputRequest `json:"photos"`
}

type InspectionItemRequest struct {
	ItemName string `json:"item_name" binding:"required"`
	Status   string `json:"status" binding:"required"` // GOOD, FAIR, POOR, BROKEN
	Notes    string `json:"notes"`
}

type AssetPhotoInputRequest struct {
	ObjectKey string `json:"object_key" binding:"required"`
	ImageType string `json:"image_type" binding:"required"`
	IsPrimary bool   `json:"is_primary"`
}

// Market Price Engine DTOs
type MarketPriceQuery struct {
	CategoryID    uuid.UUID `json:"category_id" form:"category_id"`
	CategoryName  string    `json:"category_name" form:"category_name"`
	Brand         string    `json:"brand" form:"brand" binding:"required"`
	Model         string    `json:"model" form:"model" binding:"required"`
	Variant       string    `json:"variant" form:"variant"`
	Specification string    `json:"specification" form:"specification"`
	Year          int       `json:"year" form:"year"`
	Condition     string    `json:"condition" form:"condition"`
}

type MarketPriceResult struct {
	RecommendedPrice int64                      `json:"recommended_price"`
	MinimumPrice     int64                      `json:"minimum_price"`
	MaximumPrice     int64                      `json:"maximum_price"`
	MedianPrice      int64                      `json:"median_price"`
	TrimmedMeanPrice int64                      `json:"trimmed_mean_price"`
	ConfidenceScore  int                        `json:"confidence_score"`
	ComparableCount  int                        `json:"comparable_count"`
	HistoricalPrice  int64                      `json:"historical_price"`
	Comparables      []MarketComparableResponse `json:"comparables"`
}

type MarketComparableResponse struct {
	Source          string    `json:"source"`
	ExternalID      string    `json:"external_id"`
	Title           string    `json:"title"`
	URL             string    `json:"url"`
	Price           int64     `json:"price"`
	Location        string    `json:"location"`
	Condition       string    `json:"condition"`
	SellerType      string    `json:"seller_type"`
	Brand           string    `json:"brand"`
	Model           string    `json:"model"`
	Variant         string    `json:"variant"`
	Specification   string    `json:"specification"`
	FetchedAt       time.Time `json:"fetched_at"`
	SimilarityScore float64   `json:"similarity_score"`
}

// Appraisal DTOs
type CreateAppraisalRequest struct {
	AssetID                    uuid.UUID `json:"asset_id" binding:"required"`
	MarketPrice                int64     `json:"market_price" binding:"required"`
	MarketPriceMin             int64     `json:"market_price_min"`
	MarketPriceMax             int64     `json:"market_price_max"`
	MarketConfidence           int       `json:"market_confidence"`
	HistoricalPrice            int64     `json:"historical_price"`
	ConditionAdjustmentPercent float64   `json:"condition_adjustment_percent"`
	AppraiserPrice             int64     `json:"appraiser_price" binding:"required"`
	AppraiserNotes             string    `json:"appraiser_notes"`
	LoanToValue                float64   `json:"loan_to_value" binding:"required"`
}

// Pawn Transaction DTOs
type CreatePawnTransactionRequest struct {
	CustomerID      uuid.UUID `json:"customer_id" binding:"required"`
	AppraisalID     uuid.UUID `json:"appraisal_id"`
	PrincipalAmount int64     `json:"principal_amount" binding:"required"`
	InterestRate    float64   `json:"interest_rate"`
	InterestAmount  int64     `json:"interest_amount"`
	AdminFee        int64     `json:"administration_fee"`
	StorageFee      int64     `json:"storage_fee"`
	TenorDays       int       `json:"tenor_days"`

	// Taksiran penaksir (dipakai bersama AssetID dari alur Gadai Baru).
	// Plafon = AppraiserPrice x LTV seragam (dari pengaturan), dihitung di server.
	AssetID                    uuid.UUID `json:"asset_id"`
	AppraiserPrice             int64     `json:"appraiser_price"`
	MarketReference            int64     `json:"market_reference"`
	ConditionAdjustmentPercent float64   `json:"condition_adjustment_percent"`
	AppraiserNotes             string    `json:"appraiser_notes"`
}

type ApprovalActionRequest struct {
	Action string `json:"action" binding:"required"` // APPROVE / REJECT
	Notes  string `json:"notes"`
}

type DisbursementRequest struct {
	Method          string `json:"method" binding:"required"` // CASH, BANK_TRANSFER, EWALLET
	BankName        string `json:"bank_name"`
	AccountNumber   string `json:"account_number"`
	ReferenceNumber string `json:"reference_number"`
	// Optional storage location; defaults to Gudang Utama / Rak A1 / Box 01 when empty.
	Warehouse string `json:"warehouse"`
	Rack      string `json:"rack"`
	Box       string `json:"box"`
}

// Payment DTOs
type PaymentCalculationResponse struct {
	OutstandingPrincipal int64 `json:"outstanding_principal"`
	AccruedInterest      int64 `json:"accrued_interest"`
	AdminFee             int64 `json:"admin_fee"`
	StorageFee           int64 `json:"storage_fee"`
	PenaltyFee           int64 `json:"penalty_fee"`
	DaysOverdue          int   `json:"days_overdue"`
	TotalPayoff          int64 `json:"total_payoff"`

	// Skema periode 10 hari
	PeriodFee       int64  `json:"period_fee"`        // biaya admin per periode (10% pokok)
	PeriodsBehind   int    `json:"periods_behind"`    // periode yang sudah lewat jatuh tempo
	ExtensionsUsed  int    `json:"extensions_used"`   // perpanjangan yang sudah dibayar
	ExtensionsLeft  int    `json:"extensions_left"`   // sisa kesempatan perpanjangan
	MaxExtensions   int    `json:"max_extensions"`    // batas perpanjangan (3)
	NextPeriodStart string `json:"next_period_start"` // periode perpanjangan berikutnya
	NextPeriodEnd   string `json:"next_period_end"`
	GraceDays       int    `json:"grace_days"`
	FinalDeadline   string `json:"final_deadline"`   // akhir periode perpanjangan ke-3 (batas terakhir)
	AuctionEligible bool   `json:"auction_eligible"` // sudah lewat batas terakhir -> boleh ditandai Siap Lelang
}

type CreatePaymentRequest struct {
	PaymentType     string `json:"payment_type" binding:"required"` // INTEREST_PAYMENT, PARTIAL_PAYMENT, EXTENSION_PAYMENT, FULL_PAYOFF
	Amount          int64  `json:"amount" binding:"required"`
	PaymentMethod   string `json:"payment_method" binding:"required"`
	ReferenceNumber string `json:"reference_number"`
	Notes           string `json:"notes"`
}

// Asset Release DTOs
type AssetReleaseRequest struct {
	// Nomor nota SBG yang dibawa nasabah (scan QR / ketik), wajib cocok dengan transaksi
	SBGCode          string `json:"sbg_code" binding:"required"`
	ReceiverName     string `json:"receiver_name" binding:"required"`
	ReceiverIDNumber string `json:"receiver_id_number"`
	ProofObjectKey   string `json:"proof_object_key"`
	Notes            string `json:"notes"`
}

// Dashboard DTOs
type DashboardSummaryResponse struct {
	ActiveLoansCount      int64 `json:"active_loans_count"`
	TotalLoanOutstanding  int64 `json:"total_loan_outstanding"`
	TotalAssetMarketValue int64 `json:"total_asset_market_value"`
	TodayDisbursement     int64 `json:"today_disbursement"`
	TodayPayment          int64 `json:"today_payment"`
	InterestIncomeTotal   int64 `json:"interest_income_total"`
	OverdueCount          int64 `json:"overdue_count"`
	TotalCustomers        int64 `json:"total_customers"`
	StoredAssetsCount     int64 `json:"stored_assets_count"`
	CompletedLoansCount   int64 `json:"completed_loans_count"`

	// Pendapatan = biaya admin 10% (saat pencairan + tiap perpanjangan / periode telat)
	IncomeTotal      int64 `json:"income_total"`       // sejak awal
	IncomeMonth      int64 `json:"income_month"`       // bulan berjalan
	IncomeAdminAwal  int64 `json:"income_admin_awal"`  // bulan berjalan: admin saat pencairan
	IncomeExtensions int64 `json:"income_extensions"`  // bulan berjalan: admin perpanjangan & periode telat
	TodayNetCashOut  int64 `json:"today_net_cash_out"` // uang tunai keluar hari ini (pokok - admin dipotong)
}

// Audit Log Query DTO
type AuditLogQuery struct {
	Entity string `json:"entity" form:"entity"`
	Action string `json:"action" form:"action"`
	Page   int    `json:"page" form:"page,default=1"`
	Limit  int    `json:"limit" form:"limit,default=20"`
}

// Tandai nota sudah dicetak. Tanpa payment_id = nota SBG transaksi; dengan payment_id = bukti bayar.
type MarkPrintedRequest struct {
	PaymentID *uuid.UUID `json:"payment_id"`
}

// Ubah status risiko nasabah (alasan wajib untuk PERINGATAN / BLACKLIST)
type UpdateRiskStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=LANCAR PERINGATAN BLACKLIST"`
	Note   string `json:"note"`
}

type AppSettingsResponse struct {
	LTVPercent float64 `json:"ltv_percent"`
	GraceDays  int     `json:"grace_days"` // masa tenggang setelah jatuh tempo sebelum masuk periode berikutnya
}

type UpdateGraceRequest struct {
	GraceDays *int `json:"grace_days" binding:"required,gte=0,lte=30"`
}

type AuctionActionRequest struct {
	Action string `json:"action" binding:"required,oneof=MARK UNMARK"`
	Note   string `json:"note"`
}

type UpdateLTVRequest struct {
	LTVPercent float64 `json:"ltv_percent" binding:"required,gt=0,lte=100"`
}

// ---------- Admin / laporan ----------
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

type CreateUserRequest struct {
	Username string     `json:"username" binding:"required,min=3"`
	FullName string     `json:"full_name" binding:"required"`
	Email    string     `json:"email"`
	Role     string     `json:"role" binding:"required"`
	BranchID *uuid.UUID `json:"branch_id"`
	Password string     `json:"password" binding:"required"`
}

type UpdateUserRequest struct {
	FullName string     `json:"full_name" binding:"required"`
	Role     string     `json:"role" binding:"required"`
	BranchID *uuid.UUID `json:"branch_id"`
	IsActive bool       `json:"is_active"`
}

type AdminResetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required"`
}

type BranchSummary struct {
	ID          uuid.UUID `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Address     string    `json:"address"`
	Phone       string    `json:"phone"`
	IsActive    bool      `json:"is_active"`
	StaffCount  int64     `json:"staff_count"`
	ActiveLoans int64     `json:"active_loans"`
	Outstanding int64     `json:"outstanding"`
	ItemsStored int64     `json:"items_stored"`
}

type PaymentRow struct {
	ID               uuid.UUID  `json:"id"`
	PaymentNumber    string     `json:"payment_number"`
	PaymentType      string     `json:"payment_type"`
	PrincipalPaid    int64      `json:"principal_paid"`
	InterestPaid     int64      `json:"interest_paid"`
	AdminPaid        int64      `json:"admin_paid"`
	StoragePaid      int64      `json:"storage_paid"`
	PenaltyPaid      int64      `json:"penalty_paid"`
	TotalAmount      int64      `json:"total_amount"`
	PaymentMethod    string     `json:"payment_method"`
	ReceiptPrintedAt *time.Time `json:"receipt_printed_at"`
	CreatedAt        time.Time  `json:"created_at"`
	PawnID           uuid.UUID  `json:"pawn_id"`
	PawnNumber       string     `json:"pawn_number"`
	CustomerName     string     `json:"customer_name"`
	ExtensionNumbers string     `json:"extension_numbers"` // perpanjangan ke berapa yang dibayar, mis. "1" atau "2,3"
}

type BranchReport struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Disbursed   int64  `json:"disbursed"`
	AdminIncome int64  `json:"admin_income"`
	FeeIncome   int64  `json:"fee_income"`
	TotalIncome int64  `json:"total_income"`
	Outstanding int64  `json:"outstanding"`
	ItemsStored int64  `json:"items_stored"`
}

type DailyCashflow struct {
	Day       string `json:"day"`
	Disbursed int64  `json:"disbursed"`
	Collected int64  `json:"collected"`
}

type CategoryShare struct {
	Category  string `json:"category"`
	Count     int64  `json:"count"`
	Principal int64  `json:"principal"`
}

// Pendapatan per periode: admin awal, perpanjangan 1, 2, 3 (dan telat di atas batas)
type PeriodIncome struct {
	Period int    `json:"period"` // 0 = periode awal, 1..3 = perpanjangan ke-n, 4 = di atas batas (telat)
	Label  string `json:"label"`
	Count  int64  `json:"count"`
	Amount int64  `json:"amount"`
}

type ReportSummary struct {
	PeriodIncome     []PeriodIncome  `json:"period_income"`
	From             string          `json:"from"`
	To               string          `json:"to"`
	TotalDisbursed   int64           `json:"total_disbursed"`
	TotalIncome      int64           `json:"total_income"`
	TotalOutstanding int64           `json:"total_outstanding"`
	TotalItemsStored int64           `json:"total_items_stored"`
	Branches         []BranchReport  `json:"branches"`
	Daily            []DailyCashflow `json:"daily"`
	Categories       []CategoryShare `json:"categories"`
}

// Price list (Cek Harga) DTOs
type PriceItemRequest struct {
	Category    string `json:"category" binding:"required,oneof=Handphone Laptop Kendaraan Emas Elektronik"`
	Brand       string `json:"brand" binding:"required"`
	Model       string `json:"model" binding:"required"`
	Variant     string `json:"variant"`
	MarketPrice int64  `json:"market_price" binding:"required,gt=0"`
	LTVPercent  int    `json:"ltv_percent" binding:"omitempty,min=1,max=95"`
	Notes       string `json:"notes"`
}

// AddPawnMediaRequest attaches an uploaded file (see /storage/presigned-upload, folder "pawn-media").
type AddPawnMediaRequest struct {
	MediaType string `json:"media_type" binding:"required"` // KTP, HOLDING_FORM, ITEM, VIDEO
	ObjectKey string `json:"object_key" binding:"required"`
}

// RecapDay is one row of the daily recap (rekapan harian).
type RecapDay struct {
	Date          string `json:"date"`
	NewPawns      int    `json:"new_pawns"`
	Principal     int64  `json:"principal"`       // pokok pinjaman yang dicairkan
	StorageFeeNew int64  `json:"storage_fee_new"` // jasa penitipan dipotong saat pencairan
	CashOut       int64  `json:"cash_out"`        // uang diserahkan ke nasabah (pokok - jasa)
	Extensions    int    `json:"extensions"`      // jumlah perpanjangan
	StorageFeeExt int64  `json:"storage_fee_ext"` // jasa penitipan dari perpanjangan
	Payoffs       int    `json:"payoffs"`         // jumlah pelunasan / tebus
	PrincipalBack int64  `json:"principal_back"`  // pokok kembali dari pelunasan
	OtherIncome   int64  `json:"other_income"`    // bunga/denda/lain-lain dari pembayaran
	CashIn        int64  `json:"cash_in"`         // total uang masuk dari pembayaran
}

type RecapResponse struct {
	From   string     `json:"from"`
	To     string     `json:"to"`
	Days   []RecapDay `json:"days"`
	Totals RecapDay   `json:"totals"`
}
