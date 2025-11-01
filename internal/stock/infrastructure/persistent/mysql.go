package persistent

import (
	"common/logging"
	"context"
	"fmt"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"stock/entity"
	"time"
)

type MYSQL struct {
	db *gorm.DB
}

type StockModel struct {
	ID        int64     `gorm:"column:id"`
	ProductID string    `gorm:"column:product_id"`
	Quantity  int32     `gorm:"column:quantity"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (StockModel) TableName() string {
	return "o_stock"
}

func (d MYSQL) StartTransaction(f func(tx *gorm.DB) error) {
	_ = d.db.Transaction(f)
}
func NewMYSQL() MYSQL {
	//dsn := "user:pass@tcp(127.0..0.1:3307)/gorder?charset=utf8mb4&parseTime=True&loc=Local"
	//dsn := "root:root@tcp(localhost:3307)/gorder?charset=utf8mb4&parseTime=True&loc=Asia%2FShanghai"
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s",
		viper.GetString("mysql.user"),
		viper.GetString("mysql.password"),
		viper.GetString("mysql.host"),
		viper.GetString("mysql.port"),
		viper.GetString("mysql.dbname"),
	) + "?charset=utf8mb4&parseTime=True&loc=Local"
	//dsn := "root:Wdnmd123!@tcp(49.233.37.218:3306)/T1?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logrus.Panicf("connect mysql err:%v", err)
	}
	return MYSQL{db: db}
}
func (d MYSQL) BatchGetStockByID(ctx context.Context, productIDs []string) (results []StockModel, err error) {
	_, deferLog := logging.WhenMySQL(ctx, "BatchGetStockByID", productIDs)
	defer deferLog(results, &err)
	tx := d.db.WithContext(ctx).Where("product_id IN ?", productIDs).Find(&results).Clauses(gorm.Expr("FOR UPDATE"))
	if tx.Error != nil {
		return nil, tx.Error
	}
	return results, nil
}

func (d MYSQL) BatchUpdateStockByID(ctx context.Context, newItem []*entity.ItemWithQuantity) (err error) {
	_, deferLog := logging.WhenMySQL(ctx, "BatchUpdateStockByID", newItem)
	defer deferLog(nil, &err)
	for _, result := range newItem {
		if err := d.db.Model(&StockModel{}).
			Where("product_id = ?", result.ID).
			Updates(map[string]interface{}{
				"quantity":   result.Quantity,
				"updated_at": time.Now(),
			}).Error; err != nil {
			return err
		}

	}
	return nil
}
