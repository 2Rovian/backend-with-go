package main

import (
	"encoding/json"
	"log"
	"net/http"
)	

func main() {
	mux := http.NewServeMux();
	api := &Api{
		addr: ":8080",
	};
	
	srv := &http.Server{
		Addr: api.addr,
		Handler: mux,
	}
	
	mux.HandleFunc("GET /api", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Conent-Type", "application/json");
		w.WriteHeader(http.StatusOK);
		json.NewEncoder(w).Encode(map[string]string{"message":"Hello, World!!!"});
	});
	
	mux.HandleFunc("GET /api/users", api.GetAllUsers);
	mux.HandleFunc("POST /api/users", api.PostUser);
	mux.HandleFunc("DELETE /api/users/{id}", api.DeleterUser);
	
	err := srv.ListenAndServe();
	if err != nil {
		log.Fatal("Error on listening server");
	}
}