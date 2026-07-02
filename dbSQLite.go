package main

import (
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "log"
)

func CreateDatabase() *gorm.DB {
    database, err := gorm.Open(sqlite.Open("sqlitedb/apiDB.db"), &gorm.Config{})
    if err != nil {
        log.Fatal(err)
    }
    return database
}

func DbMigrateModels(database *gorm.DB) error {
    err := database.AutoMigrate(
        &Batch{},
    )
    if err != nil {
        log.Fatal(err)
        return err
    }
    return nil
}

func CreateBatch(database *gorm.DB, batch Batch) (Batch, error) {
    result := database.Create(&batch)
    if result.Error != nil {
        return batch, result.Error
    }
    return batch, nil
}

func GetBatchByID(database *gorm.DB, batchID uint) (Batch, error) {
    var batch Batch
    result := database.First(&batch, batchID)
    if result.Error != nil {
        return batch, result.Error
    }
    return batch, nil
}

func DeleteBatchByID(database *gorm.DB, batchID uint) error {
    result := database.Delete(&Batch{}, batchID)
    if result.Error != nil {
        return result.Error
    }
    if result.RowsAffected == 0 {
        return gorm.ErrRecordNotFound
    }
    return nil
}

func GetAllBatches(database *gorm.DB) ([]Batch, error) {
    var batches []Batch
    result := database.Find(&batches)
    if result.Error != nil {
        return nil, result.Error
    }
    return batches, nil
}