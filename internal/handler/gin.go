package handler

import "github.com/gin-gonic/gin"

type Gin struct {
	*gin.Engine
}

func (g *Gin) OnStart() error {
	g.Engine = gin.Default()
	return nil
}

func (g *Gin) OnStop() error {
	return nil
}
