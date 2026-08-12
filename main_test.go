package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	// Inicializamos la conexion si la variable db es nil
	if db == nil {
		var err error
		// Ajusta las credenciales si difieren en tu XAMPP/MySQL
		db, err = sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/bia_energy")
		if err != nil {
			panic(err)
		}
	}

	r := gin.Default()
	r.GET("/consumption", handleConsumption) // Usa el nombre exacto de tu handler en main.go
	return r
}

func TestGetConsumptionSuccess(t *testing.T) {
	router := setupTestRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/consumption?meters_ids=1&start_date=2023-01-01&end_date=2023-01-05&kind_period=daily", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Se esperaba codigo %d pero se obtuvo %d", http.StatusOK, w.Code)
	}
}

func TestGetConsumptionMissingParams(t *testing.T) {
	router := setupTestRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/consumption", nil)
	router.ServeHTTP(w, req)

	if w.Code == http.StatusOK {
		t.Errorf("Se esperaba un codigo de error pero se obtuvo %d", w.Code)
	}
}
