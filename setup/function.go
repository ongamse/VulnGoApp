package setup

import (
	"database/sql"
	"errors"

	"github.com/govwa/user"
	"github.com/govwa/util/config"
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

	// Seed users are inserted with bound parameters; the password hashes are
	// computed at runtime from environment-supplied passwords (see seedUsers).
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

// seedUserHashes hashes the env-supplied seed passwords exactly as the login
// path does (user.Md5Sum). It fails closed when either password is unset, so
// no default credentials are ever created.
func seedUserHashes() (string, string, error) {
	adminPass := config.Cfg.AdminPassword
	user1Pass := config.Cfg.User1Password
	if adminPass == "" || user1Pass == "" {
		return "", "", errors.New("GOVWA_ADMIN_PASSWORD and GOVWA_USER1_PASSWORD must be set to seed users")
	}
	return user.Md5Sum(adminPass), user.Md5Sum(user1Pass), nil
}

func createUsersTable() error {

	adminHash, user1Hash, err := seedUserHashes()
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
