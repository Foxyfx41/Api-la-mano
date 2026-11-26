package structure

type Artist struct {
	Id    int    `json:"id" gorm:"primaryKey"`
	Nom   string `json:"name" binding:"required"`
	Genre string `json:"genre" binding:"required"`
}

type Artistpatch struct {
	Nom   *string `json:"name"`
	Genre *string `json:"genre"`
}

type Concert struct {
	Id        int    `json:"id" gorm:"primaryKey"`
	Date      string `json:"date" binding:"required"`
	Artist_id int    `json:"artist_id" binding:"required"`
	Venue_id  int    `json:"venue_id" binding:"required"`
}

type Venue struct {
	Id    int    `json:"id" gorm:"primaryKey"`
	Ville string `json:"city" binding:"required"`
	Pays  string `json:"country" binding:"required"`
}

type Concertpatch struct {
	Date      *string `json:"date"`
	Artist_id *int    `json:"artist_id"`
	Venue_id  *int    `json:"venue_id"`
}

type Venuepatch struct {
	Ville *string `json:"city"`
	Pays  *string `json:"country"`
}
