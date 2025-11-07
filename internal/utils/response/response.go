package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

const (
	StatusOK="OK"
	StatusErr="ERROR"
)

type ErrResponse struct{
	Status string `json:"status"`
	Error string `json:"error"`
}

func WriteJson(w http.ResponseWriter,status int, data any)error{
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(data)
}

func GeneralError(err error)ErrResponse{
	return ErrResponse{
		Status: StatusErr,
		Error: err.Error(),
	}
}

func ValidationError(errs validator.ValidationErrors)ErrResponse{
	var valErrs []string
	for _,err:=range errs{
		switch(err.ActualTag()){
		case "required":
			valErrs=append(valErrs, fmt.Sprintf("%s field is reuqired",err.Field()))
		default:
			valErrs=append(valErrs, fmt.Sprintf("%s is invalid",err.Field()))	
		}
	}
	return ErrResponse{
		Status: StatusErr,
		Error: strings.Join(valErrs,","),
	}
}