package main

import (
	"database/sql"
	"fmt"
	"log"
	"math"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

type MeterData struct {
	MeterID            int       `json:"meter_id"`
	Address            string    `json:"address"`
	Active             []float64 `json:"active"`
	ReactiveInductive  []float64 `json:"reactive_inductive"`
	ReactiveCapacitive []float64 `json:"reactive_capacitive"`
	Exported           []float64 `json:"exported"`
}

type Response struct {
	Period    []string    `json:"period"`
	DataGraph []MeterData `json:"data_graph"`
}

var db *sql.DB


func roundFloat(val float64, precision uint) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(val*ratio) / ratio
}

func main() {
	var err error
	dsn := "root:@tcp(127.0.0.1:3306)/bia_energy?parseTime=true"
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Error al conectar con MySQL:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Base de datos no responde:", err)
	}

	fmt.Println("¡Conexión a MySQL exitosa y servidor listo!")

	r := gin.Default()
	r.GET("/consumption", handleConsumption)

	r.Run(":8080")
}

func handleConsumption(c *gin.Context) {
	metersIDs := c.Query("meters_ids")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	kindPeriod := c.Query("kind_period")

	if metersIDs == "" || startDate == "" || endDate == "" || kindPeriod == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Faltan parámetros requeridos"})
		return
	}

	ids := strings.Split(metersIDs, ",")

	addressMap := map[string]string{
		"1": "Calle 123 # 45-67",
		"2": "Carrera 7 # 89-01",
		"3": "Avenida Siempreviva 742",
	}

	var dateFormat string
	switch kindPeriod {
	case "monthly":
		dateFormat = "%Y-%m"
	case "weekly":
		dateFormat = "%v-%x"
	case "daily":
		dateFormat = "%Y-%m-%d"
	default:
		dateFormat = "%Y-%m"
	}

	var dataGraph []MeterData
	periodSet := make(map[string]bool)
	var periodList []string

	for _, idStr := range ids {
		var meterID int
		fmt.Sscanf(idStr, "%d", &meterID)

		query := fmt.Sprintf(`
			SELECT DATE_FORMAT(timestamp, '%s') as period, SUM(value) as total_active
			FROM consumptions
			WHERE meter_id = ? AND timestamp >= ? AND timestamp <= ?
			GROUP BY period
			ORDER BY period ASC
		`, dateFormat)

		rows, err := db.Query(query, meterID, startDate, endDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al consultar la base de datos"})
			return
		}

		var activeValues []float64
		var reactiveInductive []float64
		var reactiveCapacitive []float64
		var exported []float64

		for rows.Next() {
			var periodStr string
			var totalActive float64
			if err := rows.Scan(&periodStr, &totalActive); err != nil {
				continue
			}

			if !periodSet[periodStr] {
				periodSet[periodStr] = true
				periodList = append(periodList, periodStr)
			}

			roundedActive := roundFloat(totalActive, 2)

			activeValues = append(activeValues, roundedActive)
			reactiveInductive = append(reactiveInductive, 0.0)
			reactiveCapacitive = append(reactiveCapacitive, 0.0)
			exported = append(exported, 0.0)
		}
		rows.Close()

		address := addressMap[idStr]
		if address == "" {
			address = "Dirección Mock"
		}

		meterData := MeterData{
			MeterID:            meterID,
			Address:            address,
			Active:             activeValues,
			ReactiveInductive:  reactiveInductive,
			ReactiveCapacitive: reactiveCapacitive,
			Exported:           exported,
		}

		dataGraph = append(dataGraph, meterData)
	}

	c.JSON(http.StatusOK, Response{
		Period:    periodList,
		DataGraph: dataGraph,
	})
}
