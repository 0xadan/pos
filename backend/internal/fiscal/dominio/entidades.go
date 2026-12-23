package dominio

import "time"

// CuitFiscal es un CUIT con sus datos fiscales y el estado de su certificado.
// CertVence cero = sin certificado. Huella es el SHA-256 (hex) del certificado.
type CuitFiscal struct {
	CUIT        string
	RazonSocial string
	Activo      bool
	DatosFiscalesCuit
	CertVence  time.Time
	CertHuella string
	// Cero = no se sabe. ProbadoEn: última vez que ARCA entregó un ticket de acceso con este certificado.
	CertCargadoEn time.Time
	ProbadoEn     time.Time
}

// TAGuardado es el TA tal como se persiste (cifrado): tipo propio, con los
// valores en claro, para no pasar por registro.Secreto (que los enmascara).
// Entorno es POS_ARCA; Huella, la del certificado con el que se pidió.
type TAGuardado struct {
	Entorno  string
	Huella   string
	Token    string
	Sign     string
	Generado time.Time
	Vence    time.Time
}
