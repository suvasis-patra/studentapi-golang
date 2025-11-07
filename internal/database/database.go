package database

import "github.com/suvasis-patra/studentapi/internal/types"

type DatabaseConn interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudentById(id int64)(types.Student,error)
	GetStudents()([]types.Student,error)
	UpdateStudentById(id int64,name *string,email *string,age *int)(types.Student,error)
	DeleteStudentById(id int64)error
}