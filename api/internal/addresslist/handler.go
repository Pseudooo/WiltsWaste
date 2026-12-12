package addresslist

import (
	"log/slog"
	"net/http"

	"github.com/Pseudooo/WiltsWaste/internal/services"
	"github.com/Pseudooo/WiltsWaste/internal/telemetry"
	"github.com/gin-gonic/gin"
)

type AddressListHandler struct {
	Logger          *slog.Logger
	WasteApiService services.GovWasteApiService
}

type AddressListQuery struct {
	Postcode string `form:"postcode" binding:"required"`
}

func (h *AddressListHandler) GetAddressList(ctx *gin.Context) {
	logger := telemetry.GetLoggerFromContext(ctx)

	var query AddressListQuery
	if err := ctx.ShouldBindQuery(&query); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	logger = telemetry.ConfigureContextLogger(ctx, func(baseLogger *slog.Logger) *slog.Logger {
		return baseLogger.With(
			slog.String("postcode", query.Postcode),
		)
	})

	results, err := h.WasteApiService.GetAddressListFromPostcode(ctx, query.Postcode)
	if err != nil {
		logger.Error("An error occurred when calling gov address list endpoint", slog.Any("error", err))
		ctx.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	logger = telemetry.ConfigureContextLogger(ctx, func(baseLogger *slog.Logger) *slog.Logger {
		return baseLogger.With(
			slog.Int("addresses_returned", len(results)),
		)
	})

	ctx.JSON(http.StatusOK, results)
}
