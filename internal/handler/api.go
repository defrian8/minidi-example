package handler

type API struct {
	Gin          *Gin         `di:"gin"`
	AssetHandler AssetHandler `di:"assetHandler"`
}

func (a *API) OnStart() error {
	v1 := a.Gin.Group("/v1/asset")
	{
		v1.POST("", a.AssetHandler.Create)
		v1.GET("", a.AssetHandler.List)
		v1.GET("/:id", a.AssetHandler.GetByID)
		v1.PUT("/:id", a.AssetHandler.Update)
		v1.DELETE("/:id", a.AssetHandler.Delete)
	}

	return nil
}

func (a *API) OnStop() error {
	return nil
}
