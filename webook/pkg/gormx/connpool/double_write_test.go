// Author: Lutong.li
package connpool

import (
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestConnPool(t *testing.T) {
	db, err := gorm.Open(mysql.New(mysql.Config{
		Conn: DouubleWritePool{},
	}))
	if err != nil {
		t.Fatal(err)
	}
}
