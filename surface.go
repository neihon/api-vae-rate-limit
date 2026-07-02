package main

import (
    "database/sql/driver"
    "encoding/json"
    "fmt"
    "gorm.io/gorm"
    "time"
)

type Surface struct {
    Index int         `json:"index"`
    Data  [][]float64 `json:"data"`
    MinIV float64     `json:"min_iv"`
    MaxIV float64     `json:"max_iv"`
}

// serialise into a single SQLite text column
// deserialise back out 
type SurfaceList []Surface

// for writing to db
// serialise []Surface -> JSON bytes -> string stored in the text column
func (s SurfaceList) Value() (driver.Value, error) {
    return json.Marshal(s)
}

// for receiving deserialised []Surface
func (s *SurfaceList) Scan(value interface{}) error {
    bytes, ok := value.([]byte)
    if !ok {
        return fmt.Errorf("SurfaceList.Scan: expected []byte, got %T", value)
    }
    return json.Unmarshal(bytes, s)
}

type Batch struct {

    // gorm.Model adds ID (autoincrement), CreatedAt, UpdatedAt, DeletedAt
    gorm.Model
    N_samples int         `json:"n_samples"`
    CreatedAt time.Time   `json:"created_at"`
    Surfaces  SurfaceList `json:"surfaces"   gorm:"type:text"`
}