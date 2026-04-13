package main

import (
    "backend/mq"
	"backend/config"
)

func main() {
	config.LoadEnv()
    // Load environment variables from backend/.env so mq and email packages can read them
    mq.RunPublisher()
}
