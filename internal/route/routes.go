package route

import (
	"samplegadai-backend/internal/config"
	"samplegadai-backend/internal/handler"
	"samplegadai-backend/internal/middleware"
	"samplegadai-backend/internal/storage"

	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config, h *handler.Handler, store storage.ObjectStorage) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(middleware.CORS())

	// Health check endpoint for Docker & Container monitoring
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "samplegadai-backend",
			"version": "1.0.0",
		})
	})

	api := r.Group("/api/v1")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "healthy", "service": "samplegadai-backend"})
		})

		// Signed upload/view links for KTP & asset photos (disk storage); the signature is the access check
		if disk, ok := store.(*storage.DiskStorage); ok {
			objects := handler.NewObjectHandler(disk)
			api.PUT("/storage/objects/*key", objects.Upload)
			api.GET("/storage/objects/*key", objects.View)
		}

		// Public Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/login", h.Login)
			auth.POST("/refresh", h.RefreshToken)
		}

		// Authenticated routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			// Storage Upload URL
			protected.POST("/storage/presigned-upload", h.GetPresignedUpload)

			// Customers
			cust := protected.Group("/customers")
			{
				cust.GET("", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "CASHIER", "MANAGER"), h.ListCustomers)
				cust.POST("", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "MANAGER"), h.CreateCustomer)
				cust.GET("/:id", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "CASHIER", "MANAGER"), h.GetCustomer)
				cust.PUT("/:id/risk-status", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "MANAGER"), h.UpdateCustomerRisk)
				cust.POST("/:id/documents", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "MANAGER"), h.AddCustomerDocument)
				cust.POST("/documents/:doc_id/verify-ocr", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "MANAGER"), h.VerifyKTPOCR)
			}

			// Assets & Inspection Checklist
			assets := protected.Group("/assets")
			{
				assets.GET("", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "CASHIER", "MANAGER"), h.ListAssets)
				assets.POST("", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "MANAGER"), h.CreateAsset)
				assets.GET("/categories", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "CASHIER", "MANAGER"), h.ListCategories)
				assets.GET("/:id", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "CASHIER", "MANAGER"), h.GetAsset)
			}

			// Market Price Intelligence Engine & Appraisal
			protected.GET("/market-price/search", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "MANAGER"), h.SearchMarketPrice)
			protected.POST("/appraisals", middleware.RBACMiddleware("SUPER_ADMIN", "APPRAISER", "MANAGER"), h.CreateAppraisal)

			// Price list (Cek Harga): staff-maintained market prices
			prices := protected.Group("/price-items")
			{
				prices.GET("", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "CASHIER", "MANAGER"), h.ListPriceItems)
				prices.POST("", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "MANAGER"), h.CreatePriceItem)
				prices.PUT("/:id", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "MANAGER"), h.UpdatePriceItem)
				prices.DELETE("/:id", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "MANAGER"), h.DeletePriceItem)
			}

			// Pawn Transactions & Approvals
			pawns := protected.Group("/pawn-transactions")
			{
				pawns.GET("", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "CASHIER", "MANAGER"), h.ListPawnTransactions)
				pawns.POST("", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "MANAGER"), h.CreatePawnTransaction)
				pawns.GET("/:id", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "CASHIER", "MANAGER"), h.GetPawnTransaction)
				pawns.POST("/:id/approve", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "MANAGER"), h.ApprovePawnTransaction)
				pawns.POST("/:id/disburse", middleware.RBACMiddleware("SUPER_ADMIN", "CASHIER", "MANAGER"), h.DisburseLoan)
				pawns.GET("/:id/payment-calc", middleware.RBACMiddleware("SUPER_ADMIN", "CASHIER", "MANAGER"), h.CalculatePayment)
				pawns.POST("/:id/payments", middleware.RBACMiddleware("SUPER_ADMIN", "CASHIER", "MANAGER"), h.ProcessPayment)
				pawns.POST("/:id/auction", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "MANAGER"), h.AuctionAction)
				pawns.POST("/:id/mark-printed", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "CASHIER", "MANAGER"), h.MarkPrinted)
				pawns.POST("/:id/release", middleware.RBACMiddleware("SUPER_ADMIN", "CASHIER", "MANAGER"), h.ReleaseAsset)
				pawns.POST("/:id/media", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "CASHIER", "MANAGER"), h.AddPawnMedia)
			}

			// Inventory & QR Scanning
			inventory := protected.Group("/inventory")
			{
				inventory.GET("", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "CASHIER", "MANAGER"), h.ListInventory)
				inventory.GET("/qr/:qr", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "CASHIER", "MANAGER"), h.GetInventoryByQR)
			}

			// Dashboard & Analytics
			protected.GET("/dashboard/summary", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "CASHIER", "MANAGER"), h.GetDashboardSummary)

			// Akun sendiri
			protected.POST("/auth/change-password", h.ChangePassword)

			// Kelola pengguna. Lihat & tambah: Super Admin dan Manager (Manager hanya staf cabangnya sendiri,
			// dicek di service). Ubah & reset password: Super Admin.
			protected.GET("/users", middleware.RBACMiddleware("SUPER_ADMIN", "MANAGER"), h.ListUsers)
			protected.POST("/users", middleware.RBACMiddleware("SUPER_ADMIN", "MANAGER"), h.CreateUser)
			protected.PUT("/users/:id", middleware.RBACMiddleware("SUPER_ADMIN"), h.UpdateUser)
			protected.POST("/users/:id/reset-password", middleware.RBACMiddleware("SUPER_ADMIN"), h.ResetUserPassword)

			// Cabang, pembayaran & laporan (data asli)
			protected.GET("/branches", h.ListBranches)
			protected.GET("/payments", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "CASHIER", "MANAGER"), h.ListPayments)
			protected.GET("/reports/summary", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "MANAGER"), h.ReportSummary)

			// Pengaturan aplikasi (LTV seragam)
			protected.GET("/settings", h.GetAppSettings)
			protected.PUT("/settings/ltv", middleware.RBACMiddleware("SUPER_ADMIN", "MANAGER"), h.UpdateLTV)
			protected.PUT("/settings/grace", middleware.RBACMiddleware("SUPER_ADMIN", "MANAGER"), h.UpdateGrace)

			// Audit Logs
			protected.GET("/audit-logs", middleware.RBACMiddleware("SUPER_ADMIN", "MANAGER"), h.ListAuditLogs)

			// Bukti pembayaran
			protected.POST("/payments/:payment_id/proof", middleware.RBACMiddleware("SUPER_ADMIN", "CASHIER", "MANAGER"), h.UploadPaymentProof)
			protected.GET("/payments/:payment_id/proof", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "CASHIER", "MANAGER"), h.GetPaymentProof)

			// Rekapan harian (owner + staf cabang)
			protected.GET("/reports/recap", middleware.RBACMiddleware("SUPER_ADMIN", "ADMIN", "APPRAISER", "CASHIER", "MANAGER"), h.GetRecap)
		}
	}

	return r
}
