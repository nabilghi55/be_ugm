package service

import (
	"math"
	"time"

	"samplegadai-backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Skema periode gadai klien
const (
	PeriodDays    = 10 // satu periode = 10 hari
	MaxExtensions = 3  // maksimal 3x perpanjangan (total 40 hari)
)

// periodFeeOf: biaya admin per periode = biaya admin awal transaksi (default 10% x pokok)
func periodFeeOf(p *model.PawnTransaction) int64 {
	if p.AdministrationFee > 0 {
		return p.AdministrationFee
	}
	return int64(math.Round(float64(p.PrincipalAmount) * 0.10))
}

func daysPastDue(due, now time.Time) int {
	d := time.Date(due.Year(), due.Month(), due.Day(), 0, 0, 0, 0, now.Location())
	n := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if !n.After(d) {
		return 0
	}
	return int(n.Sub(d).Hours() / 24)
}

// recordPeriods mencatat n periode perpanjangan berurutan (masing-masing 10 hari, biaya fee)
// yang dibayar oleh satu pembayaran. Mengembalikan jatuh tempo terakhir.
func recordPeriods(tx *gorm.DB, pawn *model.PawnTransaction, paymentID uuid.UUID, n int, fee int64) (time.Time, error) {
	var count int64
	tx.Model(&model.PawnExtension{}).Where("pawn_transaction_id = ?", pawn.ID).Count(&count)
	due := pawn.DueDate
	for i := 0; i < n; i++ {
		newDue := due.AddDate(0, 0, PeriodDays)
		ext := &model.PawnExtension{
			PawnTransactionID: pawn.ID,
			PaymentID:         paymentID,
			OldDueDate:        due,
			NewDueDate:        newDue,
			DaysExtended:      PeriodDays,
			AdminFeePaid:      fee,
			ExtensionNumber:   int(count) + i + 1,
			CreatedAt:         time.Now(),
		}
		if err := tx.Create(ext).Error; err != nil {
			return due, err
		}
		due = newDue
	}
	return due, nil
}
