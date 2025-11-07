package postgres

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "github.com/lib/pq"
	"github.com/suvasis-patra/studentapi/internal/config"
	"github.com/suvasis-patra/studentapi/internal/types"
)

type Postgres struct {
	Db *sql.DB
}

func New(cfg *config.Config)(*Postgres,error){
	db,err:=sql.Open("postgres",cfg.DatabaseUrl)
	if err!=nil{
		return nil,err
	}
	createStudentTable:=`CREATE TABLE IF NOT EXISTS students
	(
	  id SERIAL PRIMARY KEY,
	  name TEXT NOT NULL,
	  email TEXT UNIQUE NOT NULL,
	  age INT NOT NULL,
	  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`
	_,dbErr:=db.Exec(createStudentTable)
	if dbErr!=nil{
		return nil,dbErr
	}
	return &Postgres{Db: db},nil
}

func (p *Postgres) CreateStudent(name string, email string, age int) (int64, error){
	stmt,err:=p.Db.Prepare("INSERT INTO students (name,email,age) VALUES ($1,$2,$3) RETURNING id")
	if err!=nil{
		return 0,err
	}
	defer stmt.Close()
	var lastId int64
	err = stmt.QueryRow(name, email, age).Scan(&lastId)
	if err != nil {
		return 0, err
	}
	return lastId, nil
}

func (p *Postgres) GetStudentById(id int64)(types.Student,error){
	var student types.Student
	stmt,err:=p.Db.Prepare("SELECT id,name,email,age FROM students WHERE id=$1")
	if err!=nil{
		return student,err
	}
	defer stmt.Close()
	row:=stmt.QueryRow(id)
	rowErr:=row.Scan(&student.Id,&student.Name,&student.Email,&student.Age)
	if rowErr!=nil{
		if rowErr==sql.ErrNoRows{
			return student,fmt.Errorf("student with id %d is not found",id)
		}
		return student,rowErr
	}
	return student,nil
}

func (p *Postgres) GetStudents()([]types.Student,error){
	rows,err:=p.Db.Query("SELECT id,name,email,age FROM students")
	if err!=nil{
		return nil,err
	}
	defer rows.Close()
	var students []types.Student
	for rows.Next(){
		var s types.Student
		if rowErr:=rows.Scan(&s.Id,&s.Name,&s.Email,&s.Age); rowErr!=nil{
			return nil,rowErr
		}
		students=append(students, s)
	}
	if rowErr:=rows.Err();rowErr!=nil{
		return nil,rowErr
	}
	return students,nil
}

func (p *Postgres) UpdateStudentById(id int64,name *string,email *string,age *int)(types.Student,error){
	setParts:=[]string{}
	args:=[]any{}
	query:="UPDATE students SET "
	if name!=nil{
		setParts=append(setParts, "name=$"+fmt.Sprint(len(args)+1))
		args=append(args, *name)
	}
	if email!=nil{
		setParts=append(setParts, "email=$"+fmt.Sprint(len(args)+1))
		args=append(args, *email)
	}
	if age!=nil{
		setParts=append(setParts, "age=$"+fmt.Sprint(len(args)+1))
		args=append(args, *age)
	}
	if len(setParts) == 0 {
		return types.Student{}, errors.New("no fields to update")
	}
	query+=strings.Join(setParts,",")+" WHERE id=$"+fmt.Sprint(len(args)+1)+" RETURNING id,name,email,age"
	args=append(args, id)
	var s types.Student
	err:=p.Db.QueryRow(query,args...).Scan(&s.Id,&s.Name,&s.Email,&s.Age)
	if err!=nil{
		return s,err
	}
	return s,nil
}

func (p *Postgres) DeleteStudentById(id int64)error{
	result, err := p.Db.Exec("DELETE FROM students WHERE id = $1", id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no student found with id %d", id)
	}

	return nil
}