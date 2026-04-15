STEP BY STEP PROCEDURE TO RUN THE REPOSITORY 

Change your directery to backend and follow the listed commands 
1. cd docker-postgres 
2. docker-compose up -d  
   and also choose a particular model 
   docker exec -it chatbot_ollama ollama run llama3
3. cd ..
4. go mod init 
5. go mod tidy
6. Add the .env file in the backend : on git bash := touch .env
   open .env and add the variables 
   1. DB_CONNECTION_STRING = postgres://postgres:password@localhost:5432/iitk_chatbot?sslmode=disable
   2. SMTP_EMAIL= Add your mail id here
   3. SMTP_PASSWORD = generate the password of yours using mygoogle.com and enabling the 2 step verfications
   4. APP_BASE_URL=http://localhost:3000
7. go run backend 

change you direcory to My_Chat_bot : cd ..
follow these commands for starting the frontend 

1. rm -rf .next
2. npm install
3. npm run dev
