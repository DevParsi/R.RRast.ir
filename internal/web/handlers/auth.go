package handlers

import (
	"errors"
	"fmt"
	"html/template"
	"net/http"

	"github.com/DevParsi/R.RRast.ir/internal/auth"
	"github.com/DevParsi/R.RRast.ir/internal/db"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	database       *db.DB
	sessionManager *scs.SessionManager
}

func NewAuthHandler(database *db.DB, sessionManager *scs.SessionManager) *AuthHandler {
	return &AuthHandler{
		database:       database,
		sessionManager: sessionManager,
	}
}

func (h *AuthHandler) renderTemplate(c *gin.Context, statusCode int, templateName string, data map[string]interface{}) {
	isLoggedIn := h.sessionManager.Exists(c.Request.Context(), "userID")
	data["IsLoggedIn"] = isLoggedIn

	if isLoggedIn {
		data["Username"] = "کاربر"
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(statusCode)

	tmpl, err := template.ParseFiles(
		"internal/web/templates/base.html",
		fmt.Sprintf("internal/web/templates/%s.html", templateName),
	)
	if err != nil {
		c.String(500, "Internal Server Error")
		return
	}

	if err := tmpl.ExecuteTemplate(c.Writer, "base.html", data); err != nil {
		c.String(500, "Internal Server Error")
		return
	}
}

func (h *AuthHandler) ShowLogin(c *gin.Context) {
	h.renderTemplate(c, 200, "login", map[string]interface{}{
		"Title": "ورود",
	})
}

func (h *AuthHandler) ProcessLogin(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	if username == "" || password == "" {
		h.renderTemplate(c, 400, "login", map[string]interface{}{
			"Title": "ورود",
			"Error": "نام کاربری و رمز عبور الزامی است",
		})
		return
	}

	user, err := auth.Login(h.database, username, password)
	if err != nil {
		h.renderTemplate(c, 401, "login", map[string]interface{}{
			"Title": "ورود",
			"Error": "نام کاربری یا رمز عبور اشتباه است",
		})
		return
	}

	h.sessionManager.Put(c.Request.Context(), "userID", user.ID)
	c.Redirect(http.StatusSeeOther, "/dashboard")
}

func (h *AuthHandler) ShowRegister(c *gin.Context) {
	h.renderTemplate(c, 200, "register", map[string]interface{}{
		"Title": "ثبت‌نام",
	})
}

func (h *AuthHandler) ProcessRegister(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	confirmPassword := c.PostForm("confirm_password")

	if username == "" || password == "" || confirmPassword == "" {
		h.renderTemplate(c, 400, "register", map[string]interface{}{
			"Title": "ثبت‌نام",
			"Error": "تمام فیلدها الزامی است",
		})
		return
	}

	if password != confirmPassword {
		h.renderTemplate(c, 400, "register", map[string]interface{}{
			"Title": "ثبت‌نام",
			"Error": "رمز عبور و تکرار آن یکسان نیست",
		})
		return
	}

	user, err := auth.Register(h.database, username, password)
	if err != nil {
		errorMsg := "خطا در ثبت‌نام"
		if errors.Is(err, auth.ErrUsernameTaken) {
			errorMsg = "این نام کاربری قبلاً گرفته شده است"
		}
		h.renderTemplate(c, 400, "register", map[string]interface{}{
			"Title": "ثبت‌نام",
			"Error": errorMsg,
		})
		return
	}

	h.sessionManager.Put(c.Request.Context(), "userID", user.ID)
	c.Redirect(http.StatusSeeOther, "/dashboard")
}

func (h *AuthHandler) Logout(c *gin.Context) {
	_ = h.sessionManager.Destroy(c.Request.Context())
	c.Redirect(http.StatusSeeOther, "/login")
}

func (h *AuthHandler) RenderDashboard(c *gin.Context) {
	h.renderTemplate(c, 200, "dashboard", map[string]interface{}{
		"Title":    "داشبورد",
		"Username": "کاربر",
	})
}
