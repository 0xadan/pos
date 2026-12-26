-- T-NUE-74 (RF-09): cuándo se cargó el certificado y cuándo ARCA contestó bien por última vez con él.
ALTER TABLE cuit_monotributo ADD COLUMN cert_cargado_en TEXT;
ALTER TABLE cuit_monotributo ADD COLUMN probado_en TEXT;

-- La fecha de carga de los certificados que ya están sale de la auditoría. La de la última prueba no se sabe.
UPDATE cuit_monotributo SET cert_cargado_en = (
	SELECT MAX(fecha_hora) FROM log_auditoria
	WHERE json_extract(detalle_json, '$.accion') = 'certificado_cargado'
	  AND json_extract(detalle_json, '$.cuit') = cuit_monotributo.cuit
) WHERE cert_cifrado IS NOT NULL;
