-- 0004_secreto: secretos cifrados con la clave de datos (T-PC1-07, ADR 0009).
-- Es configuración, no registro: se reemplaza y se borra. El valor es el
-- texto "v1:…" de cifrado.Cifrador, atado al propósito por el AAD.
-- Fechas: TEXT en UTC con formato 2006-01-02T15:04:05.000Z.

CREATE TABLE secreto (
	proposito     TEXT NOT NULL PRIMARY KEY
	              CHECK (length(proposito) BETWEEN 1 AND 128 AND proposito NOT GLOB '*[^ -~]*'),
	valor_cifrado TEXT NOT NULL CHECK (valor_cifrado GLOB 'v1:?*'),
	created_at    TEXT NOT NULL CHECK (created_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'),
	updated_at    TEXT NOT NULL CHECK (updated_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT;
