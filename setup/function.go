package setup

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"

	"github.com/govwa/util/database"
)

const (
	DropUsersTable = `DROP TABLE IF EXISTS Users`

	CreateUsersTable = `CREATE TABLE Users (
		id int(10) NOT NULL AUTO_INCREMENT,
		uname varchar(100) NOT NULL,
		pass varchar(100) NOT NULL,
		PRIMARY KEY (id)
	  ) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=latin1`

	// Password hashes are computed at runtime from environment-supplied
	// passwords (GOVWA_ADMIN_PASSWORD, GOVWA_USER1_PASSWORD) and bound as parameters.
	InsertUsers = `INSERT INTO Users VALUES (1,'admin',?),(2,'user1',?)`

	DropProfilesTable = `DROP TABLE IF EXISTS Profile`

	CreateProfilesTable = `CREATE TABLE Profile (
		profile_id int(10) NOT NULL AUTO_INCREMENT,
		user_id int(10) NOT NULL,
		full_name varchar(100) NOT NULL,
		city varchar(100) NOT NULL,
		phone_number varchar(15) NOT NULL,
		PRIMARY KEY (profile_id)
	  ) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=latin1`

	InsertProfile = `INSERT INTO Profile VALUES (1,1,'Andro','Jakarta','08882112345'),(2,2,'Rocky','Bandung','08882112345')`
)

var DB *sql.DB
var err error

/*func init() {
	DB, err = database.Connect()
	if err != nil {
		log.Println(err.Error())
	}
}*/

// seedPasswordHash returns the stored (md5, matching the login check) hash for
// the password supplied in the named environment variable. It fails closed when
// the variable is unset or empty so no default credential is ever seeded.
func seedPasswordHash(envName string) (string, error) {
	pw := os.Getenv(envName)
	if pw == "" {
		return "", fmt.Errorf("environment variable %s must be set to seed the Users table", envName)
	}
	sum := md5.Sum([]byte(pw))
	return hex.EncodeToString(sum[:]), nil
}

func createUsersTable() error {

	adminHash, err := seedPasswordHash("GOVWA_ADMIN_PASSWORD")
	if err != nil {
		return err
	}
	user1Hash, err := seedPasswordHash("GOVWA_USER1_PASSWORD")
	if err != nil {
		return err
	}

	DB, err = database.Connect()

	_, err = DB.Exec(DropUsersTable)
	if err != nil {
		return err
	}
	_, err = DB.Exec(CreateUsersTable)
	if err != nil {
		return err
	}
	_, err = DB.Exec(InsertUsers, adminHash, user1Hash)
	if err != nil {
		return err
	}
	return nil
}

func createProfileTable() error {
	_, err = DB.Exec(DropProfilesTable)
	if err != nil {
		return err
	}
	_, err = DB.Exec(CreateProfilesTable)
	if err != nil {
		return err
	}
	_, err = DB.Exec(InsertProfile)
	if err != nil {
		return err
	}
	return nil
}
