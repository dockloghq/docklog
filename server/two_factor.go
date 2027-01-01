package server

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"docklog/config"
	"docklog/db"
	"docklog/middleware"
	"docklog/models"
	"docklog/secrets"
	"docklog/totp"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

const (
	recoveryCodes = 10
	// codeTwoFactor tells the sign-in form to ask for the second step.
	codeTwoFactor = "TWO_FACTOR_REQUIRED"
)

var errCodeUnreadable = errors.New("The codes of this account cannot be checked, because SECRET_KEY has changed. Use a recovery code.")

func totpOwner(userID int) string { return "totp " + strconv.Itoa(userID) }

func twoFactorKey(userID int) string { return "2fa:" + strconv.Itoa(userID) }

func hashRecoveryCode(code string) string {
	code = strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code))
	// The codes are random and long, so a slow hash is not needed.
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

func twoFactorEnabled(userID int) (bool, error) {
	var on bool
	err := db.DB.QueryRow("SELECT COALESCE(totp_secret, '') <> '' FROM users WHERE id = ?", userID).Scan(&on)
	return on, err
}

// useSecondStep accepts a code of the app or a recovery code, each once. The
// conditions in the statements make that true for two requests at a time too.
func useSecondStep(userID int, code string) (recovery, ok bool, err error) {
	var sealed string
	var last int64
	if err := db.DB.QueryRow("SELECT COALESCE(totp_secret, ''), COALESCE(totp_last_step, 0) FROM users WHERE id = ?", userID).Scan(&sealed, &last); err != nil {
		return false, false, err
	}
	changed := func(query string, args ...any) (bool, error) {
		result, err := db.DB.Exec(query, args...)
		if err != nil {
			return false, err
		}
		count, err := result.RowsAffected()
		return count > 0, err
	}
	if used, err := changed("DELETE FROM recovery_codes WHERE user_id = ? AND hash = ?", userID, hashRecoveryCode(code)); err != nil || used {
		return used, used, err
	}
	secret, err := secrets.Open(sealed, totpOwner(userID))
	if err != nil {
		return false, false, errCodeUnreadable
	}
	step, valid := totp.Check(string(secret), code, last, time.Now())
	if !valid {
		return false, false, nil
	}
	ok, err = changed("UPDATE users SET totp_last_step = ? WHERE id = ? AND COALESCE(totp_last_step, 0) < ?", step, userID, step)
	return false, ok, err
}

// secondStep finishes a sign-in with a password for accounts with two-factor
// sign-in. It reports the method, or has answered the request with an error.
func (s *Server) secondStep(c echo.Context, userID int) (method string, done bool, err error) {
	on, err := twoFactorEnabled(userID)
	if err != nil {
		return "", false, err
	}
	if !on {
		return "password", true, nil
	}
	code := strings.TrimSpace(c.FormValue("code"))
	if code == "" {
		return "", false, c.JSON(http.StatusUnauthorized, map[string]string{"error": "Enter the code from your authenticator app.", "code": codeTwoFactor})
	}
	limited := middleware.LoginRateLimit.IsLimited(twoFactorKey(userID), maxLoginFailures, loginFailureWindow)
	if limited {
		return "", false, c.JSON(http.StatusTooManyRequests, map[string]string{"error": "Too many wrong codes. Try again later."})
	}
	recovery, ok, err := useSecondStep(userID, code)
	if err != nil && !errors.Is(err, errCodeUnreadable) {
		return "", false, err
	}
	if !ok {
		message := "That code is not valid. Use the newest one."
		if err != nil {
			message = err.Error()
		}
		middleware.LoginRateLimit.RecordFailure(twoFactorKey(userID))
		middleware.LoginRateLimit.RecordFailure(c.RealIP())
		s.audit(userID, s.auditActor(&models.UserClaims{ID: userID}), "sign_in", "account", "Forbidden", "Right password, but wrong two-factor code, from "+c.RealIP())
		return "", false, c.JSON(http.StatusUnauthorized, map[string]string{"error": message, "code": codeTwoFactor})
	}
	middleware.LoginRateLimit.Clear(twoFactorKey(userID))
	if recovery {
		return "password and recovery code", true, nil
	}
	return "password and two-factor code", true, nil
}

// endSessions makes every token of a user invalid.
func endSessions(userID any) error {
	_, err := db.DB.Exec("UPDATE users SET password_version = COALESCE(password_version, 1) + 1 WHERE id = ?", userID)
	return err
}

// confirmPassword asks for the password again, so that an open browser is not
// enough. Accounts of single sign-on have none here.
func confirmPassword(c echo.Context, allowSSO bool) error {
	user := requestClaims(c)
	if middleware.LoginRateLimit.IsLimited(twoFactorKey(user.ID), maxLoginFailures, loginFailureWindow) {
		return jsonError(http.StatusTooManyRequests, "Too many attempts. Try again later.")
	}
	var hash string
	if err := db.DB.QueryRow("SELECT password FROM users WHERE id = ?", user.ID).Scan(&hash); err != nil {
		return err
	}
	if hash == "" {
		if allowSSO {
			return nil
		}
		return jsonError(http.StatusBadRequest, "This account signs in with single sign-on. Turn on the second step there.")
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(c.FormValue("password"))) != nil {
		middleware.LoginRateLimit.RecordFailure(twoFactorKey(user.ID))
		return jsonError(http.StatusBadRequest, "The password is wrong.")
	}
	return nil
}

func (s *Server) registerTwoFactorRoutes(r *echo.Group) {
	// own refuses what makes no sense without an account with a password here.
	own := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if config.AuthDisabled {
				return jsonError(http.StatusForbidden, "Sign-in is turned off.")
			}
			return next(c)
		}
	}
	r.GET("/user/two-factor", func(c echo.Context) error {
		user := requestClaims(c)
		on, err := twoFactorEnabled(user.ID)
		if err != nil {
			return err
		}
		var left int
		if err := db.DB.QueryRow("SELECT COUNT(*) FROM recovery_codes WHERE user_id = ?", user.ID).Scan(&left); err != nil {
			return err
		}
		return c.JSON(http.StatusOK, map[string]any{"enabled": on, "recovery_codes_left": left})
	}, own)

	// The secret is saved only once a code shows that the app has it.
	r.POST("/user/two-factor/new", func(c echo.Context) error {
		secret := totp.NewSecret()
		return c.JSON(http.StatusOK, map[string]string{"secret": secret, "uri": totp.URI(secret, requestClaims(c).Username)})
	}, own)

	r.POST("/user/two-factor", func(c echo.Context) error {
		if err := confirmPassword(c, false); err != nil {
			return err
		}
		user := requestClaims(c)
		secret := c.FormValue("secret")
		step, ok := totp.Check(secret, c.FormValue("code"), 0, time.Now())
		if !ok {
			return jsonError(http.StatusBadRequest, "That code is not valid. Is the clock of your phone right?")
		}
		sealed, err := secrets.Seal([]byte(secret), totpOwner(user.ID))
		if err != nil {
			return err
		}
		tx, err := db.DB.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		result, err := tx.Exec("UPDATE users SET totp_secret = ?, totp_last_step = ? WHERE id = ? AND COALESCE(totp_secret, '') = ''", sealed, step, user.ID)
		if err != nil {
			return err
		}
		if count, _ := result.RowsAffected(); count == 0 {
			return jsonError(http.StatusConflict, "Two-factor sign-in is already on.")
		}
		if _, err := tx.Exec("DELETE FROM recovery_codes WHERE user_id = ?", user.ID); err != nil {
			return err
		}
		codes := make([]string, recoveryCodes)
		for i := range codes {
			codes[i] = totp.NewCode()
			if _, err := tx.Exec("INSERT INTO recovery_codes (user_id, hash) VALUES (?, ?)", user.ID, hashRecoveryCode(codes[i])); err != nil {
				return err
			}
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		s.auditRequest(c, "TWO_FACTOR_ON", "account", "Success", "Turned on two-factor sign-in")
		return c.JSON(http.StatusOK, map[string]any{"recovery_codes": codes})
	}, own)

	r.POST("/user/two-factor/off", func(c echo.Context) error {
		if err := confirmPassword(c, false); err != nil {
			return err
		}
		if err := removeTwoFactor(requestClaims(c).ID); err != nil {
			return err
		}
		s.auditRequest(c, "TWO_FACTOR_OFF", "account", "Success", "Turned off two-factor sign-in")
		return c.NoContent(http.StatusNoContent)
	}, own)

	// Ends every session, then gives this browser a new one.
	r.POST("/user/sign-out-everywhere", func(c echo.Context) error {
		user := requestClaims(c)
		if err := endSessions(user.ID); err != nil {
			return err
		}
		claims := &models.UserClaims{ID: user.ID}
		if err := db.DB.QueryRow("SELECT password_version FROM users WHERE id = ?", user.ID).Scan(&claims.PasswordVersion); err != nil {
			return err
		}
		if err := middleware.RefreshClaimsFromDB(claims); err != nil {
			return err
		}
		access, refresh, err := middleware.IssueTokenPair(claims)
		if err != nil {
			return err
		}
		s.auditRequest(c, "SIGN_OUT_EVERYWHERE", "account", "Success", "Ended all other sessions")
		return c.JSON(http.StatusOK, map[string]string{"access_token": access, "refresh_token": refresh})
	}, own)

	// Administrators help people who have lost their phone or a device.
	admin := r.Group("/admin/users", s.adminMiddleware())
	admin.DELETE("/:id/two-factor", func(c echo.Context) error {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			return jsonError(http.StatusNotFound, "There is no such user.")
		}
		if err := removeTwoFactor(id); err != nil {
			return err
		}
		s.auditRequest(c, "TWO_FACTOR_OFF", "User:"+strconv.Itoa(id), "Success", "Administrator turned off two-factor sign-in")
		return c.NoContent(http.StatusNoContent)
	})
	admin.POST("/:id/sign-out", func(c echo.Context) error {
		if err := endSessions(c.Param("id")); err != nil {
			return err
		}
		if _, err := db.DB.Exec("DELETE FROM api_tokens WHERE user_id = ?", c.Param("id")); err != nil {
			return err
		}
		s.auditRequest(c, "SIGN_OUT_EVERYWHERE", "User:"+c.Param("id"), "Success", "Administrator ended all sessions and deleted the API tokens")
		return c.NoContent(http.StatusNoContent)
	})
}

func removeTwoFactor(userID int) error {
	if err := db.RemoveTwoFactor(userID); err != nil {
		log.Printf("Two-factor sign-in of user %d could not be turned off: %v", userID, err)
		return err
	}
	return nil
}
