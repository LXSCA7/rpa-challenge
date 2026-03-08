package ports

type ChallengeSolver interface {
	Solve() (string, string, error)
	GetName() string
}
