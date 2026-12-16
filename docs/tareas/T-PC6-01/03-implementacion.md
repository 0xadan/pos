# Implementación — T-PC6-01 (tanda 2)

Tanda 1: commit b8045ce (migración 0048, dominio, repositorio y servicio de listas en `catalogo`).

## Tanda 2 — lectura con IA, confirmación, comparación y API
- Puerto `LLM.LeerLista` + `gemini/lista.go` (PDF como `document`, JPG/PNG como `image`, sin reintento) + `falso/lista.go` (`ResponderLista`; lectura fija: variante A si el último byte del archivo es par, B si es impar).
- `boletas.NuevoListas` generaliza `Disco` (carpeta `listas/`, jpg/png/pdf). `listas/` no entra al backup: el paquete copia solo un `VACUUM INTO` de `pos.db`, `config/` y secretos, nunca `POS_DIR_DATOS`.
- `compras_ia/servicio/lista.go`: `LeerLista`, `ConfirmarLista`, `PurgarListas`; `adaptadores/catalogo/lista.go`, `adaptadores/sqlite` (`LecturasLista`), `adaptadores/http/lista.go`; `GET /api/compras/listas/comparar` en `catalogo/adaptadores/http/listas.go`. Las 3 rutas en `permisos.Vedadas`.
- Config `lista_confianza_minima` y `lista_lecturas_por_dia` (`config/ia.json`).

## Desvíos del plan
- `catalogo`: se agregó `Servicio.CargaListaPorToken` y `LeerCargaListaPorToken` en el repositorio (el plan no lo listaba; hace falta para `ya_cargada`, `lista_repetida` y la purga).
- `ia_clave_danada` (409) se devuelve con ese código para las listas, como pide el contrato; las boletas siguen con `ia_sin_clave`.
- `ConfirmarLista` también marca `lista_vencida` si el pendiente tiene más de 24 h aunque la purga todavía no lo haya borrado.
- Un costo por unidad menor a un centavo en la lectura marca la línea `pack_invalido` (no tildable); el rechazo duro `400` queda en la confirmación (catálogo).
- `gemini/boleta.go`: se extrajo `postearInteraction` y `filasModelo` (compartidos con listas); sin cambio de comportamiento.
- `RevisarCostos` se llama en tandas de 200 (tope del catálogo) y la mejor otra cotización se busca por producto.
- `config_test.go` (existente): se agregaron los dos campos nuevos a los valores esperados por defecto.
