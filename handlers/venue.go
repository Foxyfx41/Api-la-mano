package handlers

import (
	"errors"
	"strconv"

	"red/structure"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func PatchVenue(c *gin.Context) {
	var venue structure.Venue
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err = DB.First(&venue, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var modif structure.Venuepatch
	if err := c.ShouldBindJSON(&modif); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	// seuls les champs envoyés sont modifiés
	if modif.Ville != nil {
		venue.Ville = *modif.Ville
	}
	if modif.Pays != nil {
		venue.Pays = *modif.Pays
	}

	if err := DB.Save(&venue).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, venue)
}

func GetVenues(c *gin.Context) {
	liste := []structure.Venue{}
	DB.Find(&liste)
	c.JSON(200, liste)
}

func CreateVenue(c *gin.Context) {
	var nouveau structure.Venue
	if err := c.ShouldBindJSON(&nouveau); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	nouveau.Id = 0 // l'id est doné par la base
	if err := DB.Create(&nouveau).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, nouveau)
}

// PutVenue remplace entièrement la ressource : tous les champs sont obligatoires.
func PutVenue(c *gin.Context) {
	var venue structure.Venue
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err = DB.First(&venue, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var modif structure.Venuepatch
	if err := c.ShouldBindJSON(&modif); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if modif.Ville == nil || modif.Pays == nil {
		c.JSON(400, gin.H{"error": "champs obligatoires : city, country"})
		return
	}
	venue.Ville = *modif.Ville
	venue.Pays = *modif.Pays

	if err := DB.Save(&venue).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, venue)
}

func DeleteVenue(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	result := DB.Delete(&structure.Venue{}, id)
	if result.Error != nil {
		c.JSON(500, gin.H{"error": result.Error.Error()})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "record not found"})
		return
	}
	c.Status(204)
}

func GetVenue(c *gin.Context) {
	var venue structure.Venue
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err = DB.First(&venue, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, venue)
}
