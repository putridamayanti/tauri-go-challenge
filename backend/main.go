package main

import (
	"challenge/config/config"
	"challenge/config/mongo"
	playlistApi "challenge/internal/playlist/api"
	playlistHandlers "challenge/internal/playlist/socket"
	userApi "challenge/internal/user/api"
	userHandlers "challenge/internal/user/socket"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	socketio "github.com/googollee/go-socket.io"
	"github.com/googollee/go-socket.io/engineio"
	"github.com/googollee/go-socket.io/engineio/transport"
	"github.com/googollee/go-socket.io/engineio/transport/websocket"
	"log"
	"net/http"
	"os"
)

func main() {
	config.Load()

	mongo.Connect(config.MongoDbUri, config.MongoDbDatabaseName)

	// Socket Io
	ws := websocket.Default
	ws.CheckOrigin = func(r *http.Request) bool { return true }

	socketIo := socketio.NewServer(&engineio.Options{
		Transports: []transport.Transport{ws},
	})

	socketIo.OnConnect("/", func(s socketio.Conn) error {
		log.Println("User connected")
		return nil
	})

	userHandlers.RegisterUserHandlers(socketIo)
	playlistHandlers.RegisterPlaylistHandlers(socketIo)

	socketIo.OnError("/", func(s socketio.Conn, e error) {
		log.Println("SOCKET ERROR:", e)
	})

	go func() {
		err := socketIo.Serve()
		if err != nil {
			log.Fatal(err)
		}
	}()
	defer func(socketIo *socketio.Server) {
		err := socketIo.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(socketIo)

	// Gin Router
	router := gin.Default()
	router.Use(gin.Recovery())

	router.Any("/socket.io/*any", gin.WrapH(socketIo))

	router.Use(cors.Default())

	userApi.RegisterAuthRoutes(router)
	userApi.RegisterUserRoutes(router)

	playlistApi.RegisterPlaylistRoutes(router)

	port := "8000"
	if os.Getenv("PORT") != "" {
		port = os.Getenv("PORT")
	}

	err := router.Run(":" + port)
	if err != nil {
		return
	}
}
