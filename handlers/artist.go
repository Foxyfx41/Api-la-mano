package handlers

import (
	"errors"
	"strconv"

	"red/structure"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// DB est la connexion utilisée par tous les handlers, remplie par main.
var DB *gorm.DB

func GetArtists(c *gin.Context) {
	liste := []structure.Artist{}
	DB.Find(&liste)
	c.JSON(200, liste)
}

func CreateArtist(c *gin.Context) {
	var nouveau structure.Artist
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

func PatchArtist(c *gin.Context) {
	var artist structure.Artist
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err = DB.First(&artist, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var modif structure.Artistpatch
	if err := c.ShouldBindJSON(&modif); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	// seuls les champs envoyés sont modifiés
	if modif.Nom != nil {
		artist.Nom = *modif.Nom
	}
	if modif.Genre != nil {
		artist.Genre = *modif.Genre
	}

	if err := DB.Save(&artist).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, artist)
}

// PutArtist remplace entièrement la ressource : tous les champs sont obligatoires.
func PutArtist(c *gin.Context) {
	var artist structure.Artist
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err = DB.First(&artist, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var modif structure.Artistpatch
	if err := c.ShouldBindJSON(&modif); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if modif.Nom == nil || modif.Genre == nil {
		c.JSON(400, gin.H{"error": "champs obligatoires : name, genre"})
		return
	}
	artist.Nom = *modif.Nom
	artist.Genre = *modif.Genre

	if err := DB.Save(&artist).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, artist)
}

func DeleteArtist(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	result := DB.Delete(&structure.Artist{}, id)
	if result.Error != nil {
		c.JSON(500, gin.H{"error": result.Error.Error()})
		return
	} else {
		if err := DB.Where("artist_id = ?", id).Delete(&structure.Concert{}).Error; err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "record not found"})
		return
	}
	c.Status(204)
}

func GetArtist(c *gin.Context) {
	var artist structure.Artist
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err = DB.First(&artist, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, artist)
}
