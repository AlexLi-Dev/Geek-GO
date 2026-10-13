package main

import (
	"context"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Product struct {
	//gorm.Model
	ID    uint `gorm:"primary_key,autoIncrement"`
	Code  string
	Price uint
}

func main() {
	dsn := "webook:123456@tcp(127.0.0.1:13306)/webook?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		//DryRun: true,
	})
	if err != nil {
		panic("failed to connect database")
	}
	fmt.Println("connect database success", db)

	db = db.Debug()
	//var products Product
	//db.Model(&Product{}).Update("Price", 100)
	//
	//db.Model(&products).Updates(map[string]interface{}{
	//	"Price": 200,
	//	"Code":  "F42",
	//})

	ctx := context.Background()

	// Migrate the schema
	db.AutoMigrate(&Product{})

	// Create
	err = gorm.G[Product](db).Create(ctx, &Product{Code: "D42", Price: 100})

	// Read
	product, err := gorm.G[Product](db).Where("id = ?", 1).First(ctx)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("found:", product)
	products, err := gorm.G[Product](db).Where("code = ?", "D42").Find(ctx) // find product with code D42
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("found:", products)

	// Update - update product's price to 200
	rows, err := gorm.G[Product](db).Where("id = ?", product.ID).Update(ctx, "Price", 200)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("updated rows:", rows)
	// Update - 更新多个字段
	rows, err = gorm.G[Product](db).Where("id = ?", product.ID).Updates(ctx, Product{Code: "D42", Price: 100})
	if err != nil {
		panic(err)
	}
	fmt.Println("updated rows:", rows)

	// Delete
	rows, err = gorm.G[Product](db).Where("id = ?", product.ID).Delete(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("deleted rows:", rows)
}
