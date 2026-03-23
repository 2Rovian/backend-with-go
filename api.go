package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
)

type Api struct {
	addr string
}

var users = []User{};
var err_generic_message = map[string]string{"message":"something went wrong"};

func (api *Api) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json");
	w.WriteHeader(200);
	err := json.NewEncoder(w).Encode(&users);
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError);
		json.NewEncoder(w).Encode(err_generic_message);
	}
}

func (api *Api) PostUser(w http.ResponseWriter, r *http.Request) {
	var new_user User;
 	err := json.NewDecoder(r.Body).Decode(&new_user);
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError);
		json.NewEncoder(w).Encode(err_generic_message);
		return;
	}
	
	if len(users) == 0 {
		new_user.ID = 1;
	} else {	
		new_user.ID = users[len(users)-1].ID + 1;
	}
	
	for _, existing_user := range users {
		if new_user.Username == existing_user.Username || new_user.ID == existing_user.ID {
			w.WriteHeader(http.StatusConflict);
			json.NewEncoder(w).Encode(map[string]string{"message": "user already exist"});
			return;
		} 
	}
	
	w.WriteHeader(http.StatusCreated);
	users = append(users, new_user);
	json.NewEncoder(w).Encode(&new_user);
}

func (api *Api) DeleterUser(w http.ResponseWriter, r *http.Request) {
	user_id_str := r.PathValue("id");
	
	user_id, err := strconv.Atoi(user_id_str);
	if err != nil {
		w.WriteHeader(http.StatusBadRequest);
		json.NewEncoder(w).Encode(map[string]string{"message":"invalid id"})
		return;
	}
	
	for index, existing_user := range users {
		if existing_user.ID == user_id {
			users = slices.Delete(users, index, index + 1);
			w.WriteHeader(http.StatusNoContent);
			return;
		}
	}
	
	w.WriteHeader(http.StatusNotFound);
	json.NewEncoder(w).Encode(map[string]string{"message": "user not found"});
}