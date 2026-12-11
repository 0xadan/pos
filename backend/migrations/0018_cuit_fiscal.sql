-- T-PC3-01, ADR 0037: coherencia de los datos fiscales, el certificado y el TA de cuit_monotributo.
-- No agrega columnas (0013 ya las tiene). Solo hacia adelante; 0013 no se edita.
-- Los triggers de UPDATE se disparan solo si el UPDATE toca estas columnas: pagos sigue
-- editando la razón social y la baja de filas viejas sin que esto las revise.

CREATE TRIGGER cuit_monotributo_fiscal_insert BEFORE INSERT ON cuit_monotributo
WHEN (NEW.punto_venta IS NOT NULL AND (NEW.punto_venta < 1 OR NEW.punto_venta > 99999))
  OR ((NEW.cert_cifrado IS NULL) <> (NEW.clave_privada_cifrada IS NULL))
  OR ((NEW.cert_cifrado IS NULL) <> (NEW.cert_vence IS NULL))
  OR (NEW.cert_cifrado IS NOT NULL AND NEW.cert_cifrado NOT GLOB 'v1:*')
  OR (NEW.clave_privada_cifrada IS NOT NULL AND NEW.clave_privada_cifrada NOT GLOB 'v1:*')
  OR (NEW.ta_cifrado IS NOT NULL AND NEW.ta_cifrado NOT GLOB 'v1:*')
  OR (NEW.cert_vence IS NOT NULL AND NEW.cert_vence NOT GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
  OR (NEW.ta_cifrado IS NOT NULL AND NEW.cert_cifrado IS NULL)
BEGIN
	SELECT RAISE(ABORT, 'cuit_monotributo: datos fiscales, certificado o TA incoherentes');
END;

CREATE TRIGGER cuit_monotributo_fiscal_update
BEFORE UPDATE OF punto_venta, cert_cifrado, clave_privada_cifrada, cert_vence, ta_cifrado ON cuit_monotributo
WHEN (NEW.punto_venta IS NOT NULL AND (NEW.punto_venta < 1 OR NEW.punto_venta > 99999))
  OR ((NEW.cert_cifrado IS NULL) <> (NEW.clave_privada_cifrada IS NULL))
  OR ((NEW.cert_cifrado IS NULL) <> (NEW.cert_vence IS NULL))
  OR (NEW.cert_cifrado IS NOT NULL AND NEW.cert_cifrado NOT GLOB 'v1:*')
  OR (NEW.clave_privada_cifrada IS NOT NULL AND NEW.clave_privada_cifrada NOT GLOB 'v1:*')
  OR (NEW.ta_cifrado IS NOT NULL AND NEW.ta_cifrado NOT GLOB 'v1:*')
  OR (NEW.cert_vence IS NOT NULL AND NEW.cert_vence NOT GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
  OR (NEW.ta_cifrado IS NOT NULL AND NEW.cert_cifrado IS NULL)
BEGIN
	SELECT RAISE(ABORT, 'cuit_monotributo: datos fiscales, certificado o TA incoherentes');
END;
