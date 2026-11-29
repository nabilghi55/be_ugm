package handler

import (
	"net/http"
	"strconv"
	"time"

	"samplegadai-backend/internal/dto"
	"samplegadai-backend/internal/service"
	"samplegadai-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *Handler) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Password lama dan baru wajib diisi", err.Error())
		return
	}
	userID := c.MustGet("user_id").(uuid.UUID)
	if err := h.svc.ChangePassword(c.Request.Context(), userID, req, c.ClientIP()); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Password berhasil diganti", nil)
}

func (h *Handler) ListUsers(c *gin.Context) {
	users, err := h.svc.ListUsers(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Daftar pengguna", users)
}

func (h *Handler) CreateUser(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Data pengguna tidak lengkap", err.Error())
		return
	}
	u, err := h.svc.CreateUser(c.Request.Context(), req, c.MustGet("user_id").(uuid.UUID), c.ClientIP())
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	utils.SuccessResponse(c, http.StatusCreated, "Pengguna dibuat", u)
}

func (h *Handler) UpdateUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "ID pengguna tidak valid", nil)
		return
	}
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Data pengguna tidak lengkap", err.Error())
		return
	}
	if err := h.svc.UpdateUser(c.Request.Context(), id, req, c.MustGet("user_id").(uuid.UUID), c.ClientIP()); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Pengguna diperbarui", nil)
}

func (h *Handler) ResetUserPassword(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "ID pengguna tidak valid", nil)
		return
	}
	var req dto.AdminResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Password baru wajib diisi", err.Error())
		return
	}
	if err := h.svc.ResetUserPassword(c.Request.Context(), id, req.NewPassword, c.MustGet("user_id").(uuid.UUID), c.ClientIP()); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Password pengguna direset", nil)
}

func (h *Handler) ListBranches(c *gin.Context) {
	rows, err := h.svc.ListBranches(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Daftar cabang", rows)
}

func (h *Handler) ListPayments(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if page < 1 {
		page = 1
	}
	limit = clampLimit(limit) // dulu: > 1000 diam-diam jadi 50
	var fromPtr, toPtr *time.Time
	if c.Query("from") != "" || c.Query("to") != "" {
		from, to, err := service.ParseDateRange(c.Query("from"), c.Query("to"))
		if err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		fromPtr, toPtr = &from, &to
	}
	rows, total, err := h.svc.ListPayments(c.Request.Context(), fromPtr, toPtr, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	utils.PaginatedSuccessResponse(c, http.StatusOK, "Riwayat pembayaran", rows, page, limit, total)
}

func (h *Handler) ReportSummary(c *gin.Context) {
	from, to, err := service.ParseDateRange(c.Query("from"), c.Query("to"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	rep, err := h.svc.ReportSummary(c.Request.Context(), from, to)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Rekap laporan", rep)
}
