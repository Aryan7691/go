package main

func main(){
  
	cfg := config{
		addr: "localhost:8080",
	}

	app := &application{
		config: cfg,
	}
}