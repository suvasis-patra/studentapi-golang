package database

type DatabaseConn interface {
	CreateStudent(name string, email string, age int) (int64, error)
}