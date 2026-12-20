package setup

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"

	"github.com/govwa/util/database"
)

// seedPasswordHash reads a seed user's password from the environment and
// returns it hashed the same way the login handler hashes submitted passwords.
func seedPasswordHash(envName string) (string, error) {
	pw := os.Getenv(envName)
	if pw == "" {
		return "", errors.New(envName + " environment variable must be set to seed users")
	}
	sum := md5.Sum([]byte(pw))
	return hex.EncodeToString(sum[:]), nil
}

const (
	DropUsersTable = `DROP TABLE IF EXISTS Users`

	CreateUsersTable = `CREATE TABLE Users (
		id int(10) NOT NULL AUTO_INCREMENT,
		uname varchar(100) NOT NULL,
		pass varchar(100) NOT NULL,
		PRIMARY KEY (id)
	  ) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=latin1`

	// Seed passwords are supplied at runtime via GOVWA_ADMIN_PASSWORD and
	// GOVWA_USER1_PASSWORD; no credential hashes are committed.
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

func createUsersTable() error {

	DB, err = database.Connect()

	_, err = DB.Exec(DropUsersTable)
	if err != nil {
		return err
	}
	_, err = DB.Exec(CreateUsersTable)
	if err != nil {
		return err
	}
	adminHash, err := seedPasswordHash("GOVWA_ADMIN_PASSWORD")
	if err != nil {
		return err
	}
	userHash, err := seedPasswordHash("GOVWA_USER1_PASSWORD")
	if err != nil {
		return err
	}
	_, err = DB.Exec(InsertUsers, adminHash, userHash)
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
