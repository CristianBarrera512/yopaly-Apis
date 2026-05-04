package models

type Premiacion struct {
	ID_Premiacion      int    `json:"id_premiacion"`
	Cantidad_Premiacion int    `json:"cantidad_premiacion"`
	Descripcion        string `json:"descripcion"`
	Activo             bool   `json:"activo"`
}