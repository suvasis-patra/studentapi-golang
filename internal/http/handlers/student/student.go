package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/suvasis-patra/studentapi/internal/database"
	"github.com/suvasis-patra/studentapi/internal/types"
	"github.com/suvasis-patra/studentapi/internal/utils/response"
)

func New(db database.DatabaseConn) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){
		var student types.Student
		slog.Info("creating new student")
		decodeErr:=json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(decodeErr,io.EOF){
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(fmt.Errorf("empty body")))
			return
		}
		if decodeErr!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(decodeErr))
			return
		}
		validationErr:=validator.New().Struct(student)
		if validationErr!=nil{
			err:=validationErr.(validator.ValidationErrors)
			response.WriteJson(w,http.StatusBadRequest,response.ValidationError(err))
			return
		}
		studentId,dbErr:=db.CreateStudent(student.Name,student.Email,student.Age)
		if dbErr!=nil{
			response.WriteJson(w,http.StatusInternalServerError,response.GeneralError(dbErr))
			return
		}
		response.WriteJson(w,http.StatusCreated,map[string]int64{"id":studentId})
	}
}

func GetById(db database.DatabaseConn) http.HandlerFunc{
	return func(w http.ResponseWriter,r *http.Request){
		id:=r.PathValue("id")
		if id==""{
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(fmt.Errorf("student id is missing")))
			return
		}
		intId,castingErr:=strconv.ParseInt(id,10,64)
		if castingErr!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(castingErr))
			return 
		}
		s,err:=db.GetStudentById(intId)
		if err!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(err))
			return 
		}
		response.WriteJson(w,http.StatusOK,s)
	}
}

func GetStudents(db database.DatabaseConn)http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		students,err:=db.GetStudents()
		if err!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(err))
		}
		response.WriteJson(w,http.StatusOK,students)
	}
}

func UpdateById(db database.DatabaseConn)http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		id:=r.PathValue("id")
		if id==""{
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(fmt.Errorf("id is missing")))
			return 
		}
		intId,castingErr:=strconv.ParseInt(id,10,64)
		if castingErr!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(castingErr))
			return 
		}
		var updateStudentInfo types.UpdateStudent
		decodingErr:=json.NewDecoder(r.Body).Decode(&updateStudentInfo)
		if decodingErr!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(fmt.Errorf("Invalid information")))
		}
		s,dbErr:=db.UpdateStudentById(intId,updateStudentInfo.Name,updateStudentInfo.Email,updateStudentInfo.Age)
		if dbErr!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(dbErr))
		}
		response.WriteJson(w,http.StatusOK,s)
	}
}

func DeleteById(db database.DatabaseConn)http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		id:=r.PathValue("id")
		if id==""{
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(fmt.Errorf("id is missing")))
			return 
		}
		intId,castingErr:=strconv.ParseInt(id,10,64)
		if castingErr!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(castingErr))
			return 
		}
		err:=db.DeleteStudentById(intId)
		if err!=nil{
			response.WriteJson(w,http.StatusBadRequest,response.GeneralError(err))
		}
		response.WriteJson(w, http.StatusOK, map[string]string{
			"status":  "success",
			"message": fmt.Sprintf("student with id %d deleted successfully", intId),
		})
	}
}