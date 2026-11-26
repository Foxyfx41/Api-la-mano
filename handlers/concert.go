package handlers

import (
	"errors"
	"strconv"

	"red/structure"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func PatchConcert(c *gin.Context) {
	var concert structure.Concert
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err = DB.First(&concert, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var modif structure.Concertpatch
	if err := c.ShouldBindJSON(&modif); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	// seuls les champs envoyés sont modifiés
	if modif.Date != nil {
		concert.Date = *modif.Date
	}
	if modif.Artist_id != nil {
		concert.Artist_id = *modif.Artist_id
	}
	if modif.Venue_id != nil {
		concert.Venue_id = *modif.Venue_id
	}

	if err := DB.Save(&concert).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, concert)
}

func GetConcerts(c *gin.Context) {
	liste := []structure.Concert{}
	DB.Find(&liste)
	c.JSON(200, liste)
}

func CreateConcert(c *gin.Context) {
	var nouveau structure.Concert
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

// PutConcert remplace entièrement la ressource : tous les champs sont obligatoires.
func PutConcert(c *gin.Context) {
	var concert structure.Concert
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err = DB.First(&concert, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var modif structure.Concertpatch
	if err := c.ShouldBindJSON(&modif); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if modif.Date == nil || modif.Artist_id == nil || modif.Venue_id == nil {
		c.JSON(400, gin.H{"error": "champs obligatoires : date, artist_id, venue_id"})
		return
	}
	concert.Date = *modif.Date
	concert.Artist_id = *modif.Artist_id
	concert.Venue_id = *modif.Venue_id

	if err := DB.Save(&concert).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, concert)
}

func DeleteConcert(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	// lu avant la suppression pour connaître sa salle
	var concert structure.Concert
	err = DB.First(&concert, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if err := DB.Delete(&concert).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	// supprime la salle seulement si aucun autre concert ne l'utilise
	autres := DB.Model(&structure.Concert{}).Select("venue_id").Where("venue_id = ?", concert.Venue_id)
	if err := DB.Where("id = ? AND id NOT IN (?)", concert.Venue_id, autres).Delete(&structure.Venue{}).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.Status(204)
}

func GetConcert(c *gin.Context) {
	var concert structure.Concert
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err = DB.First(&concert, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, concert)
}
