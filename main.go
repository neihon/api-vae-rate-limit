// resources used: 
// 1: https://go.dev/doc/tutorial/web-service-gin
// 2: https://github.com/neihon/crud-api-for-ecomm/tree/main/crud-api-with-authentication-main/crudApiE-com

package main

import (

	"log"
	"strconv"
	"gorm.io/gorm"
	"github.com/gin-gonic/gin"
	"net/http"
	"encoding/json"
	"bytes"
)

// const pythonBridgeURL = "http://localhost:5000/generate"
const pythonBridgeURL = "http://localhost:5005/generate"

type generateRequest struct {
	N_samples int `json:"n_samples"`
}

type generateResponse struct {
	Surfaces [][][]float64 `json:"surfaces"`
}

func main() {
    database := CreateDatabase()
    err := DbMigrateModels(database)
    if err != nil {
        log.Fatal(err)
    }

    router := gin.Default()
    router.Use(RateLimiter())

    router.GET("/batches", getBatchList(database))
    router.GET("/batches/:id", getBatchByID(database))
    router.POST("/batches", postBatch(database))
    router.DELETE("/batches/:id", deleteBatch(database))
    router.Run("localhost:8080")
}

func getBatchList(database *gorm.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        batches, err := GetAllBatches(database)
        if err != nil {
            c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "failed to retrieve batches"})
            return
        }
        c.IndentedJSON(http.StatusOK, batches)
    }
}

// parameter sent by the clinet, then returns that batchs as a response
// GET /batches/[id]
// example: curl http://localhost:8080/batches/2

func getBatchByID(database *gorm.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        idStr := c.Param("id")
        id, err := strconv.Atoi(idStr)
        if err != nil || id <= 0 {
            c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "id must be a positive integer"})
            return
        }
        batch, err := GetBatchByID(database, uint(id))
        if err != nil {
            c.IndentedJSON(http.StatusNotFound, gin.H{"message": "batch not found"})
            return
        }
        c.IndentedJSON(http.StatusOK, batch)
    }
}

func postBatch(database *gorm.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        var req generateRequest

        if err := c.BindJSON(&req); err != nil {
            c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
            return
        }

        if req.N_samples <= 0 {
            c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "n_samples must be >= 1"})
            return
        }

        payload, err := json.Marshal(req)
        if err != nil {
            c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "failed to build request"})
            return
        }

        resp, err := http.Post(pythonBridgeURL, "application/json", bytes.NewReader(payload))
        if err != nil {
            c.IndentedJSON(http.StatusServiceUnavailable, gin.H{"message": "inference service unreachable"})
            return
        }
        defer resp.Body.Close()

        if resp.StatusCode != http.StatusOK {
            c.IndentedJSON(http.StatusBadGateway, gin.H{"message": "error in inference service"})
            return
        }

        var genResp generateResponse
        if err := json.NewDecoder(resp.Body).Decode(&genResp); err != nil {
            c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "failed to parse response"})
            return
        }

		surfaces := make([]Surface, len(genResp.Surfaces))
		for i, grid := range genResp.Surfaces {
			min, max := minMax(grid)
			surfaces[i] = Surface{
				Index: i,
				Data:  grid,
				MinIV: min,
				MaxIV: max,
			}
		}

		newBatch := Batch{
			N_samples: int(req.N_samples),
			Surfaces:  SurfaceList(surfaces),
		}

		createdBatch, err := CreateBatch(database, newBatch)

        if err != nil {
            c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "failed to store batch"})
            return
        }

        c.IndentedJSON(http.StatusCreated, createdBatch)
    }
}

func deleteBatch(database *gorm.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        idStr := c.Param("id")
        id, err := strconv.Atoi(idStr)
        if err != nil || id <= 0 {
            c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "id must be a positive integer"})
            return
        }
        err = DeleteBatchByID(database, uint(id))
        if err != nil {
            c.IndentedJSON(http.StatusNotFound, gin.H{"message": "batch not found"})
            return
        }
        c.IndentedJSON(http.StatusOK, gin.H{"message": "batch deleted", "id": id})
    }
}

// NOTE: grid[0][0] gets value in first row first column
// example: 
// [[10, 20, 30, 40],
//  [50, 60, 70, 80],
//  [85, 90, 95, 99]]
// gets "10" 

func minMax(grid [][]float64) (min, max float64) {
    min, max = grid[0][0], grid[0][0]
    for _, row := range grid {
        for _, v := range row {
            if v < min { min = v }
            if v > max { max = v }
        }
    }
    return min, max
}