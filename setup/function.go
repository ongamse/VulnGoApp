package setup

import (
	"database/sql"
	"fmt"
	"os"
	"regexp"

	"github.com/govwa/util/database"
)

// Environment variables holding the seed users' password hashes. The value
// must be the same hex digest the login handler computes from the submitted
// password (32 hex characters). See README.md for how to generate it.
const (
	envAdminPassHash = "GOVWA_ADMIN_PASSWORD_HASH"
	envUser1PassHash = "GOVWA_USER1_PASSWORD_HASH"
)

var hexHash32 = regexp.MustCompile(`^[0-9a-fA-F]{32}$`)

// seedPassHash reads a password hash from the environment and fails closed
// when it is missing or malformed.
func seedPassHash(name string) (string, error) {
	v := os.Getenv(name)
	if v == "" {
		return "", fmt.Errorf("%s is not set; export it before running setup", name)
	}
	if !hexHash32.MatchString(v) {
		return "", fmt.Errorf("%s must be a 32 character hex digest", name)
	}
	return v, nil
}

const (
	DropUsersTable = `DROP TABLE IF EXISTS Users`

	CreateUsersTable = `CREATE TABLE Users (
		id int(10) NOT NULL AUTO_INCREMENT,
		uname varchar(100) NOT NULL,
		pass varchar(100) NOT NULL,
		PRIMARY KEY (id)
	  ) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=latin1`

	// Password hashes are supplied at runtime (see seedUsers), never committed.
	InsertUsers = `INSERT INTO Users VALUES (?,?,?),(?,?,?)`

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

	// Validate credentials before touching the database (fail closed).
	adminHash, err := seedPassHash(envAdminPassHash)
	if err != nil {
		return err
	}
	user1Hash, err := seedPassHash(envUser1PassHash)
	if err != nil {
		return err
	}

	DB, err = database.Connect()
	if err != nil {
		return err
	}

	_, err = DB.Exec(DropUsersTable)
	if err != nil {
		return err
	}
	_, err = DB.Exec(CreateUsersTable)
	if err != nil {
		return err
	}
	_, err = DB.Exec(InsertUsers, 1, "admin", adminHash, 2, "user1", user1Hash)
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
