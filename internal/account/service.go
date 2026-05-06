package account

type Repo interface {
	GetAccounts(string) ([]Account, error)
	GetAccount(string, string) (Account, error)
}

type service struct {
	Repo
}

func NewService(r Repo) service {
	return service{r}
}

func (s service) GetAccounts(userId string) ([]Account, error) {
	return s.Repo.GetAccounts(userId)
}
