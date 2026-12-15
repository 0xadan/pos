-- 0038: foto del producto (RF-56, 7.2 PRODUCTO.foto_path).
-- Ruta relativa a la carpeta de fotos; NULL = sin foto. Solo deja pasar los
-- nombres que arma el servidor: p<id>-<hash>.jpg|png.
ALTER TABLE producto ADD COLUMN foto_path TEXT CHECK (
	foto_path IS NULL OR (
		length(foto_path) BETWEEN 8 AND 48
		AND foto_path GLOB 'p[0-9]*-*'
		AND foto_path NOT GLOB '*[^a-z0-9.-]*'
		AND (foto_path GLOB '*.jpg' OR foto_path GLOB '*.png')
	)
);
