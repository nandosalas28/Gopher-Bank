package dto

import "time"

type FreezeTokenDTO struct {
	ID        uint64     `json:"id"`
	Token     string     `json:"token"`
	Active    bool       `json:"active"`
	CreatedAt time.Time  `json:"createdAt"`
	RevokedAt *time.Time `json:"revokedAt,omitempty"` /*fer estuve leyendo y segun entendy omitempty nos ayuda a que si el token está activo, el campo se renderiza como nulo
	no se muestre en el json, entonces como el campo de revokedAt  puede ser nulo, si no tiene valor no se mostrara en la respuesta json,
	entiendo que lo es util para evitar mostrar campos vacios o nulos en la respuesta de la API. y ayuda cuando hay un trafico masivo de solicitudes a la API.*/
}
