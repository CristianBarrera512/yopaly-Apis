package models

type Imagen struct{
	ID_Imagen int `json:"id_imagen"`
	ID_Torneo int `json:"id_torneo"`
	URL_Imagen string `json:"url_imagen"`
	Tipo_Imagen string `json:"tipo_imagen"`
	Activo bool `json:"activo"`
}