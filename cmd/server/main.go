package main

import (
	"minidi-example/internal/bootstrap"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	bootstrap.Run()
}

// package main

// import (
// 	"fmt"

// 	"github.com/defrian8/minidi"
// )

// type Logger struct{}

// func (l *Logger) Info(msg string) {
// 	fmt.Println("[INFO]", msg)
// }

// type UserRepository struct{}

// func (r *UserRepository) FindAll() []string {
// 	return []string{"John", "Jane"}
// }

// type UserService struct {
// 	Repo *UserRepository `di:"userRepository"`
// 	Log  *Logger         `di:"logger"`
// }

// func (s *UserService) GetUsers() []string {
// 	s.Log.Info("getting users")
// 	return s.Repo.FindAll()
// }

// func main() {
// 	container := minidi.New()

// 	container.MustRegister("logger", &Logger{})
// 	container.MustRegister("userRepository", &UserRepository{})
// 	container.MustRegister("userService", &UserService{})

// 	if err := container.Start(); err != nil {
// 		panic(err)
// 	}

// 	service := container.Get("userService").(*UserService)

// 	users := service.GetUsers()

// 	fmt.Println(users)
// }
