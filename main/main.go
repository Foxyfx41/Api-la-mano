package main

import (
	"red/handlers"
	"red/structure"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func main() {

	db, err := gorm.Open(sqlite.Open("BaseDeDonee.db"), &gorm.Config{})
	if err != nil {
		panic("impossible d ouvrir la base : " + err.Error())
	}
	db.AutoMigrate(&structure.Artist{}, &structure.Venue{}, &structure.Concert{})
	handlers.DB = db

	// Données de départ
	var n int64
	db.Model(&structure.Artist{}).Count(&n)
	if n == 0 {
		db.Create(&[]structure.Artist{
			{Nom: "Zuka", Genre: "HyperPop"},
			{Nom: "Say", Genre: "HyperPop"},
			{Nom: "Cellebii", Genre: "HyperPop"},
		})
		db.Create(&structure.Venue{Ville: "Nantes", Pays: "France"})
		db.Create(&structure.Concert{Date: "06/07/2008", Artist_id: 1, Venue_id: 1})
	}

	routeur := gin.New()
	routeur.GET("/health", health)
	routeur.GET("/artists", handlers.GetArtists)
	routeur.POST("/artists", handlers.CreateArtist)
	routeur.GET("/artists/:id", handlers.GetArtist)
	routeur.PATCH("/artists/:id", handlers.PatchArtist)
	routeur.PUT("/artists/:id", handlers.PutArtist)
	routeur.DELETE("/artists/:id", handlers.DeleteArtist)
	routeur.GET("/concerts", handlers.GetConcerts)
	routeur.POST("/concerts", handlers.CreateConcert)
	routeur.GET("/concerts/:id", handlers.GetConcert)
	routeur.PATCH("/concerts/:id", handlers.PatchConcert)
	routeur.PUT("/concerts/:id", handlers.PutConcert)
	routeur.DELETE("/concerts/:id", handlers.DeleteConcert)
	routeur.GET("/venues", handlers.GetVenues)
	routeur.POST("/venues", handlers.CreateVenue)
	routeur.GET("/venues/:id", handlers.GetVenue)
	routeur.PATCH("/venues/:id", handlers.PatchVenue)
	routeur.PUT("/venues/:id", handlers.PutVenue)
	routeur.DELETE("/venues/:id", handlers.DeleteVenue)
	routeur.Run(":8080")

}

func health(c *gin.Context) {
	c.JSON(200, gin.H{"status": "ok"})
}
