package model

type Ticket struct {
	ID             uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	KodeTiket      string `json:"kode_tiket" gorm:"column:kode_tiket;type:varchar(50);not null;unique"`
	NamaEvent      string `json:"nama_event" gorm:"column:nama_event;type:varchar(150);not null"`
	DeskripsiEvent string `json:"deskripsi_event" gorm:"column:deskripsi_event;type:text"`
	JumlahTiket    int    `json:"jumlah_tiket" gorm:"column:jumlah_tiket;not null"`
	TanggalEvent   string `json:"tanggal_event" gorm:"column:tanggal_event;type:varchar(50);not null"`
}

func (Ticket) TableName() string {
	return "tickets"
}
