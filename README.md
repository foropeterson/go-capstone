# Go Capstone Project

##  Overview

This is a **Go Capstone Project** that demonstrates backend development concepts including project structure, routing, and basic server setup.

---

##  Features

* REST API structure
* Modular project organization
* Basic server setup in Go
* Easy to extend for future features

---

##  Project Structure

```
go-capstone/
│
├── main.go
├── go.mod
├── controllers/
├── routes/
├── models/
├── services/
└── README.md
```

---

##  Requirements

Make sure you have the following installed:

* Go (1.18+ recommended)
* Git

Check installation:

```bash
go version
git --version
```

---

##  How to Run the Project

### 1. Clone the repository

```bash
git clone https://github.com/foropeterson/go-capstone.git
```

### 2. Navigate into the project folder

```bash
cd go-capstone
```

### 3. Install dependencies

```bash
go mod tidy
```

### 4. Run the application

```bash
go run main.go
```

---

## Expected Output

Once the server is running, you should see something like:

```
Server running on http://localhost:8080
```

---

##  API Testing

You can test endpoints using:

* Postman
* cURL
* Browser (for GET routes)

Example:

```bash
curl http://localhost:8080/
```

---

##  Author

**Peterson Foro**
GitHub: [https://github.com/foropeterson](https://github.com/foropeterson)

---

## Future Improvements

* Add authentication (JWT)
* Connect to database (PostgreSQL/MySQL)
* Add testing suite
* Deploy to cloud (Render / AWS / Railway)

---

## License

This project is for educational purposes.
