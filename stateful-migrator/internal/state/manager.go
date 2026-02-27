package state

import (
	"encoding/gob"
	"os"
	"stateful-migrator/pkg/models"
)

func Save(filename string, state models.TaskState)error{
	file,err:=os.Create(filename)
	if err!=nil{
		return err

	}
	defer file.Close()

	encode:=gob.NewEncoder(file)
	return encode.Encode(state)
}

func Load(filename string)(models.TaskState,error){
	var state models.TaskState
	file,err:=os.Open(filename)
	if err!=nil{
		return state,err
	}
	defer file.Close()
	decoder:=gob.NewDecoder(file)
	err =decoder.Decode(&state)
	return state ,err
}