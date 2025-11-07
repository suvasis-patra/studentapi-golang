package postgres

import (
	"database/sql"

	_ "github.com/lib/pq"
	"github.com/suvasis-patra/studentapi/internal/config"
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