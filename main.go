package main


func main(){

   conf := &config{
	   commands : getCommands(),
	}

   replMain(conf)
}
