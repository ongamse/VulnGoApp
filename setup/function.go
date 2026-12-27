package setup

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"errors"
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

	// Password digests are bound at runtime from the environment (see seedPasswordHashes).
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

// seedPasswordHashes reads the demo account passwords from the environment and
// returns their digests (same scheme the login handler verifies against).
// It fails closed when either variable is unset or empty.
func seedPasswordHashes() (adminHash, user1Hash string, err error) {
	adminPw := os.Getenv("GOVWA_ADMIN_PASSWORD")
	user1Pw := os.Getenv("GOVWA_USER1_PASSWORD")
	if adminPw == "" || user1Pw == "" {
		return "", "", errors.New("GOVWA_ADMIN_PASSWORD and GOVWA_USER1_PASSWORD environment variables must be set")
	}
	return md5Sum(adminPw), md5Sum(user1Pw), nil
}

func md5Sum(text string) string {
	hasher := md5.New()
	hasher.Write([]byte(text))
	return hex.EncodeToString(hasher.Sum(nil))
}

func createUsersTable() error {

	adminHash, user1Hash, err := seedPasswordHashes()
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
