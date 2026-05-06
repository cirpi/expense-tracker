package repo

import (
	"database/sql"

	"github.com/cirpi/expense-tracker/internal/account"
)

type mysqlRepo struct {
	*sql.DB
}

func NewMysqlRepo(db *sql.DB) account.Repo {
	return &mysqlRepo{db}
}

func (m *mysqlRepo) GetAccounts(userId string) ([]account.Account, error) {
	var (
		accounts []account.Account
		er       error
	)
	rows, er := m.DB.Query("SELECT ID, TYPE, NAME FROM ACCOUNTS WHERE USER_ID = ?", userId)
	if er != nil {
		return accounts, er
	}
	defer rows.Close()
	for rows.Next() {
		entry := account.Account{}
		scanEr := rows.Scan(&entry.Id, &entry.Type, &entry.Name)
		if scanEr != nil {
			return accounts, scanEr
		}
		accounts = append(accounts, entry)
	}
	return accounts, er
}

func (m *mysqlRepo) GetAccount(userId, accountId string) (account.Account, error) {
	return account.Account{}, nil
}
