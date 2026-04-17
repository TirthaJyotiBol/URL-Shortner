// helps in generating mysql connection , using gorm

package connections

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type dBConfiguration struct {
	Username      string
	Password      string
	Database_name string
	Host          string
	Port          string
}

// connects to a new database
func dBConnecion(config dBConfiguration) (*gorm.DB,error) {
	conn_str := fmt.Sprintf("%v:%v@tcp(%v:%v)/%v?charset=utf8mb4&parseTime=True&loc=Local",
		config.Username,
		config.Password,
		config.Host,
        config.Port,
		config.Database_name,
	)
    dsn := conn_str;

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
	    log.Println("Error in connection to Database "+err.Error())
        return nil,err;
	}

    log.Println("Database connected successfully");
    return db,nil;
}

func PrimaryConnection() (*gorm.DB,error) {
    conn_config := dBConfiguration{
		Username:      "root",
		Password:      "1234",
		Host:          "127.0.0.1",
		Database_name: "golang_test",
		Port:          "3306",
	}
    return  dBConnecion(conn_config);
}
