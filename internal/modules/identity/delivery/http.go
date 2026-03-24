package delivery

import (
	_ "embed"
	"errors"
	"net/http"

	"github.com/Today-Asked/Fulfill-Backend/internal/modules/identity/domain"
	"github.com/Today-Asked/Fulfill-Backend/internal/modules/identity/usecase"
	"github.com/gin-gonic/gin"
)

//go:embed assets/register.html
var registerPage []byte

type HTTPHandler struct {
	register usecase.RegisterUseCase
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewHTTPHandler(register usecase.RegisterUseCase) *HTTPHandler {
	return &HTTPHandler{register: register}
}

func (h *HTTPHandler) RegisterRoutes(router *gin.Engine) {
	router.GET("/identity/register/demo", h.registerDemoPage)
	router.POST("/identity/register", h.registerHandler)
}

func (h *HTTPHandler) registerDemoPage(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", registerPage)
}

func (h *HTTPHandler) registerHandler(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	user, err := h.register.Execute(c.Request.Context(), domain.RegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrContactRequired),
			errors.Is(err, domain.ErrNameRequired),
			errors.Is(err, domain.ErrPasswordTooShort),
			errors.Is(err, domain.ErrInvalidEmail),
			errors.Is(err, domain.ErrInvalidPhone):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, domain.ErrEmailTaken), errors.Is(err, domain.ErrPhoneTaken):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user": user})
}
