package controller

import (
	"encoding/json"
	"financial-track/database"
	"financial-track/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestExpenseOwnership(t *testing.T) {
	db, err := gorm.Open(postgres.Open("host=localhost"), &gorm.Config{
		DryRun:                 true,
		DisableAutomaticPing:   true,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	previousDB := database.DB
	database.DB = db
	t.Cleanup(func() { database.DB = previousDB })

	owner := uuid.New()
	otherUser := uuid.New()
	var created *model.Expense
	if err := db.Callback().Create().After("gorm:create").Register("test:capture_expense", func(tx *gorm.DB) {
		created = tx.Statement.Dest.(*model.Expense)
	}); err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		// Supply the identity that the authentication middleware sets after JWT validation.
		c.Set("userId", owner.String())
	})
	router.POST("/expenses/", CreateExpense)
	router.GET("/expenses/mensal-summary", GetMensalSummary)

	t.Run("create uses the authenticated identity", func(t *testing.T) {
		body := `{"userId":"` + otherUser.String() + `","category":"FOOD","amount":10,"description":"Lanche","transactionAt":"2025-10-05 17:19"}`
		req := httptest.NewRequest(http.MethodPost, "/expenses/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != http.StatusCreated {
			t.Fatalf("status = %d, body = %s", res.Code, res.Body.String())
		}
		if created == nil || created.UserID != owner {
			t.Fatalf("created expense = %+v, want owner %s", created, owner)
		}
		var response struct{ Expense model.ExpenseResponse }
		if err := json.Unmarshal(res.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if response.Expense.UserID != owner {
			t.Fatalf("response owner = %s, want %s", response.Expense.UserID, owner)
		}
	})

	t.Run("summary scopes sum, count and list to the authenticated identity", func(t *testing.T) {
		var queries int
		if err := db.Callback().Query().After("gorm:query").Register("test:check_expense_scope", func(tx *gorm.DB) {
			queries++
			sql := tx.Statement.SQL.String()
			args := tx.Statement.Vars
			if !strings.Contains(sql, "user_id = $1") || len(args) == 0 || args[0] != owner {
				t.Errorf("summary query has wrong ownership filter: %s, args %v", sql, args)
			}
		}); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodGet, "/expenses/mensal-summary?userId="+otherUser.String(), nil)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != http.StatusOK || queries != 3 {
			t.Fatalf("status = %d, queries = %d, body = %s", res.Code, queries, res.Body.String())
		}
	})
}
