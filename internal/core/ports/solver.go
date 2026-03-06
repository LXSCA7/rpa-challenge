package ports

type ChallengeSolver interface {
	Solve() (string, error)
	GetName() string
}
