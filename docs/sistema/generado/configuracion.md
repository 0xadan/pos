# Variables de entorno y archivos de configuración

GENERADO, no editar a mano. Se regenera con `python3 scripts/documentacion/generar.py`.
Ejemplos: `grep POS_MP docs/sistema/generado/configuracion.md` y `grep '| features.json |' docs/sistema/generado/configuracion.md`.
La segunda lista no incluye las variables que usa una sola prueba (`*.spec.ts`, `*_test.sh`).
«Valor en el repo» es el de `config/`, que se copia al instalar; en la PC del local rige `/var/lib/pos/config/`.
Si falta un archivo o una clave, vale lo que diga el código que lo lee.

## Variables que lee el backend

| Variable | Por defecto | Valores | La lee |
| :--- | :--- | :--- | :--- |
| HOME | - | - | backend/cmd/server/firma.go |
| POS_ARCA | homologacion | homologacion, produccion o falso | backend/cmd/server/arca.go, backend/cmd/server/homologacion.go, backend/cmd/server/restaurarbackup.go, backend/internal/shared/diagnostico/chequeos.go |
| POS_DIRECCION | 127.0.0.1:7070 | - | backend/internal/shared/config/config.go |
| POS_DIRECCION_REMOTA | 127.0.0.1:7071 | - | backend/internal/shared/config/config.go, backend/internal/shared/diagnostico/celulares.go |
| POS_DIR_BACKUPS | $POS_DIR_DATOS/backups | - | backend/internal/shared/config/config.go |
| POS_DIR_CONFIG | $POS_DIR_DATOS/config | - | backend/internal/shared/config/config.go |
| POS_DIR_DATOS | /var/lib/pos | - | backend/cmd/server/semilla_e2e.go, backend/internal/shared/config/config.go |
| POS_DIR_SECRETOS | $POS_DIR_DATOS/secretos | - | backend/internal/shared/config/config.go |
| POS_DRIVE | google | google o falso | backend/internal/shared/config/config.go |
| POS_E2E_PIN | - | - | backend/cmd/server/semilla_e2e.go |
| POS_EAN | openfoodfacts | openfoodfacts, falso o apagado | backend/internal/shared/config/config.go |
| POS_IMPRESORA | /dev/epson-pos | - | backend/internal/shared/config/config.go |
| POS_LLM | gemini | gemini o falso | backend/internal/shared/config/config.go |
| POS_LOG_FORMATO | json | json o texto | backend/internal/shared/config/config.go |
| POS_LOG_NIVEL | info | debug, info, warn o error | backend/internal/shared/config/config.go |
| POS_MP | mercadopago | mercadopago o falso | backend/internal/shared/config/config.go |
| POS_ORIGEN_REMOTO | - | - | backend/internal/shared/config/config.go, backend/internal/shared/diagnostico/celulares.go |
| POS_TERMINAL | manual | manual o falso | backend/internal/shared/config/config.go |
| RUNTIME_DIRECTORY | - | - | backend/cmd/server/noarranca.go |

## Variables en los guiones, el Makefile y el CI

| Variable | Archivo | Uso | Por defecto ahí |
| :--- | :--- | :--- | :--- |
| POS_ARCA | Makefile | la fija | - |
| POS_ARCA | frontend/e2e/servidor.sh | la fija | - |
| POS_ARCA | scripts/instalar.sh | la fija | - |
| POS_ARCA | scripts/mint/comun.sh | la lee y la fija | - |
| POS_ARCA | scripts/mint/pos.service | la fija | - |
| POS_ARCA | scripts/restaurar.sh | la fija | - |
| POS_ARCA_CAMBIADO | scripts/instalar.sh | la lee y la fija | - |
| POS_ARCA_CAMBIADO | scripts/mint/comun.sh | la fija | - |
| POS_ARCA_ELEGIDO | scripts/instalar.sh | la lee y la fija | - |
| POS_ARCA_ELEGIDO | scripts/mint/comun.sh | la fija | - |
| POS_BINARIO | scripts/instalar.sh | la lee y la fija | - |
| POS_CAPTURAS_DIR | Makefile | la fija | - |
| POS_CHROMIUM | scripts/interfaz/kiosco.sh | la lee y la fija | - |
| POS_DIRECCION | frontend/e2e/servidor.sh | la fija | - |
| POS_DIRECCION | scripts/actualizar.sh | la lee | - |
| POS_DIRECCION | scripts/instalar.sh | la lee | - |
| POS_DIRECCION | scripts/mint/comun.sh | la lee y la fija | 127.0.0.1:7070 |
| POS_DIRECCION | scripts/mint/iniciar-caja.sh | la lee | - |
| POS_DIRECCION | scripts/mint/pos.service | la fija | - |
| POS_DIRECCION | scripts/primer-arranque.sh | la lee | - |
| POS_DIRECCION | scripts/restaurar.sh | la lee | - |
| POS_DIRECCION | scripts/volver-atras.sh | la lee | - |
| POS_DIRECCION_REMOTA | Makefile | la fija | - |
| POS_DIRECCION_REMOTA | frontend/e2e/servidor.sh | la lee y la fija | - |
| POS_DIRECCION_REMOTA | scripts/mint/configurar-celulares.sh | la fija | - |
| POS_DIR_BACKUPS | scripts/instalar.sh | la lee | - |
| POS_DIR_BACKUPS | scripts/mint/comun.sh | la lee y la fija | $POS_DIR_DATOS/backups |
| POS_DIR_BACKUPS | scripts/mint/pos.service | la fija | - |
| POS_DIR_BACKUPS | scripts/restaurar.sh | la lee | - |
| POS_DIR_CONFIG | Makefile | la fija | - |
| POS_DIR_CONFIG | frontend/e2e/servidor.sh | la fija | - |
| POS_DIR_CONFIG | scripts/instalar.sh | la lee | - |
| POS_DIR_CONFIG | scripts/interfaz/paquete.sh | la fija | - |
| POS_DIR_CONFIG | scripts/mint/comun.sh | la lee y la fija | $POS_DIR_DATOS/config |
| POS_DIR_CONFIG | scripts/mint/pos.service | la fija | - |
| POS_DIR_CONFIG | scripts/primer-arranque.sh | la lee | - |
| POS_DIR_CONFIG | scripts/restaurar.sh | la lee | - |
| POS_DIR_DATOS | Makefile | la fija | - |
| POS_DIR_DATOS | frontend/e2e/servidor.sh | la fija | - |
| POS_DIR_DATOS | scripts/instalar.sh | la lee | - |
| POS_DIR_DATOS | scripts/interfaz/paquete.sh | la fija | - |
| POS_DIR_DATOS | scripts/mint/comun.sh | la lee y la fija | /var/lib/pos |
| POS_DIR_DATOS | scripts/mint/pos.service | la fija | - |
| POS_DIR_DATOS | scripts/restaurar.sh | la lee | - |
| POS_DIR_OPT | scripts/actualizar.sh | la lee | - |
| POS_DIR_OPT | scripts/instalar.sh | la lee | - |
| POS_DIR_OPT | scripts/mint/comun.sh | la lee y la fija | /opt/pos |
| POS_DIR_OPT | scripts/primer-arranque.sh | la lee | - |
| POS_DIR_RELEASES | scripts/actualizar.sh | la lee | - |
| POS_DIR_RELEASES | scripts/instalar.sh | la lee | - |
| POS_DIR_RELEASES | scripts/mint/comun.sh | la lee y la fija | $POS_DIR_OPT/releases |
| POS_DIR_SECRETOS | scripts/instalar.sh | la lee | - |
| POS_DIR_SECRETOS | scripts/mint/comun.sh | la lee y la fija | $POS_DIR_DATOS/secretos |
| POS_DIR_SECRETOS | scripts/mint/pos.service | la fija | - |
| POS_DIR_SECRETOS | scripts/restaurar.sh | la lee | - |
| POS_DIR_SISTEMA | scripts/instalar.sh | la lee | - |
| POS_DIR_SISTEMA | scripts/mint/comun.sh | la lee y la fija | /etc |
| POS_DIR_SISTEMA | scripts/mint/configurar-celulares.sh | la lee | - |
| POS_DIR_SISTEMA | scripts/mint/verificar-cups.sh | la lee | - |
| POS_DIR_SISTEMA | scripts/mint/verificar-ups.sh | la lee | - |
| POS_DIR_SISTEMA | scripts/restaurar.sh | la lee | - |
| POS_DOC_APROBADO | .agents/adaptadores/claude/hooks/proteger.py | la fija | - |
| POS_DOC_APROBADO | plugins/pos/hooks/proteger.py | la fija | - |
| POS_DOC_APROBADO | scripts/agentes/guardarrailes.py | la lee y la fija | - |
| POS_DRIVE | .github/workflows/ci.yml | la fija | - |
| POS_DRIVE | Makefile | la fija | - |
| POS_DRIVE | frontend/e2e/servidor.sh | la fija | - |
| POS_E2E_BINARIO | frontend/e2e/paralelo.sh | la fija | - |
| POS_E2E_BINARIO | frontend/e2e/servidor.sh | la lee | - |
| POS_E2E_MEDIR | frontend/e2e/paralelo.sh | la lee | - |
| POS_E2E_PIN | frontend/e2e/ayudas.ts | la lee | - |
| POS_E2E_PIN | frontend/e2e/servidor.sh | la lee y la fija | 7391 |
| POS_E2E_PUERTO | frontend/diseno/playwright.config.ts | la lee | - |
| POS_E2E_PUERTO | frontend/e2e/ayudas.ts | la lee | - |
| POS_E2E_PUERTO | frontend/e2e/paralelo.sh | la fija | - |
| POS_E2E_PUERTO | frontend/e2e/servidor.sh | la lee | 7171 |
| POS_E2E_PUERTO | frontend/playwright.config.ts | la lee | - |
| POS_E2E_TMP | frontend/diseno/playwright.config.ts | la lee | - |
| POS_E2E_TMP | frontend/e2e/ayudas-camara.ts | la lee | - |
| POS_E2E_TMP | frontend/e2e/ayudas-conciliacion.ts | la lee | - |
| POS_E2E_TMP | frontend/e2e/ayudas.ts | la lee | - |
| POS_E2E_TMP | frontend/e2e/paralelo.sh | la fija | - |
| POS_E2E_TMP | frontend/e2e/servidor.sh | la lee | - |
| POS_E2E_TMP | frontend/playwright.config.ts | la lee | - |
| POS_E2E_TOPE_MIN | .github/workflows/ci.yml | la fija | - |
| POS_E2E_TOPE_MIN | frontend/diseno/playwright.config.ts | la lee | - |
| POS_E2E_TOPE_MIN | frontend/playwright.config.ts | la lee | - |
| POS_EAN | .github/workflows/ci.yml | la fija | - |
| POS_EAN | Makefile | la fija | - |
| POS_EAN | frontend/e2e/servidor.sh | la fija | - |
| POS_EAN | scripts/instalar.sh | la lee | - |
| POS_EAN | scripts/mint/comun.sh | la lee y la fija | openfoodfacts |
| POS_EAN | scripts/mint/pos.service | la fija | - |
| POS_FIRMA_CLAVE | scripts/empaquetar-release.sh | la lee | ${HOME:-}/.config/pos/firma-actualizaciones.clave |
| POS_IMPRESORA | .github/workflows/ci.yml | la fija | - |
| POS_IMPRESORA | Makefile | la fija | - |
| POS_IMPRESORA | frontend/e2e/servidor.sh | la fija | - |
| POS_IMPRESORA | scripts/instalar.sh | la lee | - |
| POS_IMPRESORA | scripts/interfaz/paquete.sh | la fija | - |
| POS_IMPRESORA | scripts/mint/comun.sh | la lee y la fija | /dev/epson-pos |
| POS_IMPRESORA | scripts/mint/pos.service | la fija | - |
| POS_INTERFAZ | scripts/mint/comun.sh | la lee y la fija | tauri |
| POS_INTERFAZ | scripts/mint/iniciar-caja.sh | la lee | - |
| POS_KIOSCO_PERFIL | scripts/interfaz/kiosco.sh | la lee | $HOME/.local/share/pos/kiosco |
| POS_LINK_ACTUAL | scripts/actualizar.sh | la lee | - |
| POS_LINK_ACTUAL | scripts/instalar.sh | la lee | - |
| POS_LINK_ACTUAL | scripts/mint/comun.sh | la lee y la fija | $POS_DIR_OPT/current |
| POS_LINK_ACTUAL | scripts/primer-arranque.sh | la lee | - |
| POS_LINK_ACTUAL | scripts/restablecer-pin.sh | la lee | - |
| POS_LINK_ACTUAL | scripts/restaurar.sh | la lee | - |
| POS_LINK_ACTUAL | scripts/volver-atras.sh | la lee | - |
| POS_LLM | Makefile | la fija | - |
| POS_LLM | frontend/e2e/servidor.sh | la fija | - |
| POS_LLM | scripts/instalar.sh | la lee | - |
| POS_LLM | scripts/mint/comun.sh | la lee y la fija | gemini |
| POS_LLM | scripts/mint/pos.service | la fija | - |
| POS_LOG_FORMATO | Makefile | la fija | - |
| POS_LOG_FORMATO | frontend/e2e/servidor.sh | la fija | - |
| POS_LOG_FORMATO | scripts/instalar.sh | la lee | - |
| POS_LOG_FORMATO | scripts/mint/comun.sh | la lee y la fija | json |
| POS_LOG_FORMATO | scripts/mint/pos.service | la fija | - |
| POS_LOG_NIVEL | Makefile | la fija | - |
| POS_LOG_NIVEL | frontend/e2e/servidor.sh | la fija | - |
| POS_MEDICION_DIR | scripts/interfaz/kiosco.sh | la lee | $HOME/pos-medicion |
| POS_MEDICION_DIR | scripts/interfaz/medir-ram.sh | la lee | ${HOME:-.}/pos-medicion |
| POS_MP | .github/workflows/ci.yml | la fija | - |
| POS_MP | Makefile | la fija | - |
| POS_MP | frontend/e2e/servidor.sh | la fija | - |
| POS_NO_ARRANCA | scripts/mint/comun.sh | la lee y la fija | /run/pos/no-arranca |
| POS_NO_ARRANCA | scripts/mint/iniciar-caja.sh | la lee | - |
| POS_ORIGEN_REMOTO | Makefile | la fija | - |
| POS_ORIGEN_REMOTO | frontend/e2e/servidor.sh | la fija | - |
| POS_ORIGEN_REMOTO | scripts/mint/configurar-celulares.sh | la fija | - |
| POS_PID_BACKEND | scripts/interfaz/medir-ram.sh | la lee | $(buscar_backend) |
| POS_PID_INTERFAZ | scripts/interfaz/medir-ram.sh | la lee | $(buscar_interfaz "$opcion") |
| POS_REPO | .agents/adaptadores/claude/hooks/_puente.py | la nombra | - |
| POS_REPO | plugins/pos/hooks/_puente.py | la nombra | - |
| POS_REPO | scripts/agentes/_comun.py | la lee | - |
| POS_ROLLBACK_TIMEOUT_SEG | scripts/actualizar.sh | la lee | - |
| POS_ROLLBACK_TIMEOUT_SEG | scripts/mint/comun.sh | la lee y la fija | 60 |
| POS_SERVICIO | scripts/actualizar.sh | la lee | - |
| POS_SERVICIO | scripts/instalar.sh | la lee | - |
| POS_SERVICIO | scripts/mint/comun.sh | la lee y la fija | pos.service |
| POS_SERVICIO | scripts/mint/configurar-celulares.sh | la lee | - |
| POS_SERVICIO | scripts/primer-arranque.sh | la lee | - |
| POS_SERVICIO | scripts/restaurar.sh | la lee | - |
| POS_SERVICIO | scripts/volver-atras.sh | la lee | - |
| POS_TAURI_DEB | scripts/instalar.sh | la lee | - |
| POS_TERMINAL | scripts/instalar.sh | la lee | - |
| POS_TERMINAL | scripts/mint/comun.sh | la lee y la fija | manual |
| POS_TERMINAL | scripts/mint/pos.service | la fija | - |
| POS_TMP_DISCO | scripts/agentes/tmp-rapido.sh | la lee | - |
| POS_TMP_MEMORIA | scripts/agentes/tmp-rapido.sh | la lee | /dev/shm |
| POS_USUARIO_CAJA | scripts/instalar.sh | la lee | - |
| POS_USUARIO_CAJA | scripts/mint/comun.sh | la lee y la fija | caja |
| POS_USUARIO_CAJA | scripts/mint/iniciar-caja.sh | la lee | - |
| POS_USUARIO_CAJA | scripts/mint/pos-caja.desktop | la fija | - |
| POS_USUARIO_SERVICIO | scripts/actualizar.sh | la lee | - |
| POS_USUARIO_SERVICIO | scripts/instalar.sh | la lee | - |
| POS_USUARIO_SERVICIO | scripts/mint/comun.sh | la lee y la fija | pos |
| POS_USUARIO_SERVICIO | scripts/primer-arranque.sh | la lee | - |
| POS_USUARIO_SERVICIO | scripts/restaurar.sh | la lee | - |

## Archivos de config/

| Archivo | Dónde está | Quién lo nombra en el backend |
| :--- | :--- | :--- |
| atajos.json | config/atajos.json | backend/cmd/server/main.go, backend/cmd/server/restaurarpantalla.go, backend/internal/shared/configuracion/secciones.go |
| balanza.json | config/balanza.json | backend/cmd/server/balanza.go, backend/cmd/server/main.go, backend/cmd/server/restaurarpantalla.go |
| cobros_recibidos.json | config/cobros_recibidos.json | backend/cmd/server/configuracion.go, backend/cmd/server/main.go, backend/cmd/server/restaurarpantalla.go |
| combos.json | config/combos.json | backend/cmd/server/combos.go, backend/cmd/server/main.go |
| comercio.json | config/comercio.json | backend/cmd/server/configuracion.go, backend/cmd/server/main.go, backend/cmd/server/pruebaimpresora.go, backend/cmd/server/restaurarpantalla.go, backend/internal/shared/configuracion/primeruso.go |
| features.json | config/features.json | backend/cmd/server/main.go, backend/cmd/server/restaurarpantalla.go, backend/internal/shared/configuracion/secciones.go |
| ia.json | config/ia.json | backend/cmd/server/main.go, backend/cmd/server/restaurarpantalla.go |
| ia_modelo.json | no está en el repo: lo crea la pantalla de Configuración | backend/internal/compras_ia/servicio/modelos.go |
| importador_starpos.json | config/importador_starpos.json | backend/cmd/server/main.go, backend/cmd/server/restaurarpantalla.go |
| impresora.json | config/impresora.json | backend/cmd/server/configuracion.go, backend/cmd/server/main.go, backend/cmd/server/pruebaimpresora.go, backend/cmd/server/restaurarpantalla.go |
| recargos_cuotas.json | no está en el repo: lo crea la pantalla de Configuración | backend/cmd/server/configuracion.go |
| rentabilidad.json | config/rentabilidad.json | backend/cmd/server/main.go, backend/cmd/server/rentabilidad.go |
| salud.json | config/salud.json | backend/cmd/server/main.go |

## Claves de config/

| Archivo | Clave | Valor en el repo |
| :--- | :--- | :--- |
| atajos.json | version | 1 |
| atajos.json | teclas.cobrar | "Espacio" |
| atajos.json | teclas.buscar_articulo | "A" |
| atajos.json | teclas.buscar_nombre | "M" |
| atajos.json | teclas.buscar_referencia | "B" |
| atajos.json | teclas.asignar_cliente | "W" |
| atajos.json | teclas.alternar_factura | "C" |
| atajos.json | teclas.abrir_cajon | "G" |
| atajos.json | teclas.ver_espera | "Q" |
| atajos.json | teclas.enviar_espera | "F3" |
| atajos.json | teclas.recargo | "E" |
| atajos.json | teclas.descuento | "D" |
| atajos.json | teclas.retiro | "R" |
| atajos.json | teclas.pago_proveedores | "Y" |
| atajos.json | teclas.fondo_fijo | "F" |
| atajos.json | teclas.declaracion_caja | "F2" |
| atajos.json | teclas.cierre_x | "X" |
| atajos.json | teclas.cierre_z | "Z" |
| atajos.json | teclas.reimprimir_cierres | "F6" |
| atajos.json | teclas.cancelar_ticket | "F11" |
| atajos.json | teclas.cobro_cuenta_corriente | "Alt+W" |
| atajos.json | teclas.etiquetas | "Alt+E" |
| atajos.json | teclas.consultar_ventas | "Alt+T" |
| atajos.json | teclas.reportes | "Alt+Z" |
| atajos.json | teclas.ingreso_valores | "Alt+I" |
| atajos.json | teclas.reimprimir_ultimo | "Alt+P" |
| atajos.json | teclas.consultar_precio | "V" |
| atajos.json | teclas.cambiar_usuario | "U" |
| atajos.json | teclas.ayuda | "H" |
| atajos.json | teclas.borrar_item | "Supr" |
| atajos.json | teclas.sumar_uno | "+" |
| atajos.json | teclas.restar_uno | "-" |
| atajos.json | teclas.linea_anterior | "↑" |
| atajos.json | teclas.linea_siguiente | "↓" |
| atajos.json | teclas.panel_pestana_1 | "Alt+1" |
| atajos.json | teclas.panel_pestana_2 | "Alt+2" |
| atajos.json | teclas.panel_pestana_3 | "Alt+3" |
| atajos.json | teclas.panel_pestana_4 | "Alt+4" |
| atajos.json | teclas.panel_pestana_5 | "Alt+5" |
| atajos.json | teclas.stock_articulo | "Alt+S" |
| atajos.json | teclas.volver | "Alt+V" |
| atajos.json | teclas.billete_1000 | "F5" |
| atajos.json | teclas.billete_2000 | "F6" |
| atajos.json | teclas.billete_10000 | "F7" |
| atajos.json | teclas.billete_20000 | "F8" |
| atajos.json | teclas.justo | "J" |
| atajos.json | teclas.confirmar_imprimir | "P" |
| atajos.json | teclas.medio_efectivo | "Alt+1" |
| atajos.json | teclas.medio_transferencia | "Alt+2" |
| atajos.json | teclas.medio_qr | "Alt+3" |
| atajos.json | teclas.medio_tarjeta | "Alt+4" |
| atajos.json | teclas.medio_fiado | "Alt+5" |
| balanza.json | archivo_plu | "" |
| balanza.json | formato_plu | "generico-1" |
| cobros_recibidos.json | intervalo_s | 30 |
| cobros_recibidos.json | monto_cercano_pb | 1000 |
| cobros_recibidos.json | monto_cercano_centavos | 50000 |
| combos.json | minimo_tickets | 5 |
| combos.json | maximo_sugerencias | 20 |
| combos.json | vigencia_dias | 30 |
| combos.json | dias_analisis | 90 |
| comercio.json | nombre_fantasia | (dato del local) |
| comercio.json | direccion | (dato del local) |
| comercio.json | telefono | (dato del local) |
| features.json | politica_facturacion | "digitales" |
| features.json | impresion_modo | "preguntar" |
| features.json | impresion_default | "no_imprimir" |
| features.json | redondeo_precio_multiplo_centavos | 5000 |
| features.json | arca_tope_consumidor_final_centavos | 1000000000 |
| features.json | arca_condicion_iva_receptor_default | 5 |
| features.json | monotributo_alerta_pct | [80, 95] |
| features.json | stock_control_global | false |
| features.json | balanza_serie_enabled | false |
| features.json | balanza_ean.prefijos | ["20"] |
| features.json | balanza_ean.plu_digitos | 5 |
| features.json | balanza_ean.valor | "importe" |
| features.json | balanza_ean.valor_digitos | 5 |
| features.json | balanza_ean.decimales | 0 |
| features.json | fiado_enabled | true |
| features.json | fiado_plazo_dias | 30 |
| features.json | listas_precios_enabled | false |
| features.json | reparto_enabled | false |
| features.json | visor_cliente_enabled | false |
| features.json | ia_module_enabled | true |
| features.json | asistente_enabled | false |
| features.json | multi_cuit_enabled | true |
| features.json | terminales | ["manual"] |
| features.json | mp_integracion_enabled | false |
| features.json | mp_qr_vencimiento | "PT10M" |
| features.json | controlar_lotes | false |
| features.json | transferencia_ventana.antes_min | 3 |
| features.json | transferencia_ventana.despues_min | 5 |
| features.json | transferencia_ventana.ticket_max_horas | 12 |
| features.json | agrupar_escaneos | true |
| features.json | lector_umbral_ms | 50 |
| features.json | mas_usados.cantidad | 16 |
| features.json | mas_usados.dias | 7 |
| features.json | mas_usados_activo | true |
| features.json | busqueda.tolerante | true |
| features.json | busqueda.dias_mas_vendidos | 30 |
| features.json | pin_intentos_max | 5 |
| features.json | alerta_costo_pb | 1000 |
| features.json | precio_desactualizado_dias | 30 |
| features.json | pendiente_cae_alerta_horas | 24 |
| features.json | cert_arca_alerta_dias | 30 |
| features.json | efectivo_aviso_retiro_centavos | 0 |
| features.json | oferta_margen_minimo_pb | 1500 |
| features.json | oferta_monto_aviso_pb | 9000 |
| features.json | sorteos | true |
| features.json | sorteo_gratis_por_dia | 10 |
| features.json | fuentes_codigos.openfoodfacts | true |
| features.json | fuentes_codigos.preciosclaros | true |
| features.json | fuentes_codigos.supermercados | true |
| ia.json | modelo | "gemini-3.5-flash-lite" |
| ia.json | endpoint | "https://generativelanguage.googleapis.com/v1beta/interactions" |
| ia.json | api_revision | "2026-05-20" |
| ia.json | lote | 50 |
| ia.json | timeout_segundos | 60 |
| ia.json | max_output_tokens | 8192 |
| ia.json | lista_max_output_tokens | 65536 |
| ia.json | modelo_imagen | "gemini-nano-banana-3" |
| ia.json | boleta_confianza_minima | 80 |
| ia.json | boleta_lecturas_por_dia | 30 |
| ia.json | foto_quitar_fondo_por_dia | 30 |
| ia.json | lista_confianza_minima | 80 |
| ia.json | lista_lecturas_por_dia | 30 |
| ia.json | asistente.cupo_diario | 30 |
| ia.json | asistente.borradores.etiquetas_por_pedido | 20 |
| ia.json | asistente.borradores.ofertas_por_pedido | 1 |
| ia.json | asistente.borradores.boletas_por_pedido | 1 |
| ia.json | asistente.borradores.reposiciones_por_pedido | 1 |
| ia.json | asistente.borradores.etiquetas_por_dia | 100 |
| ia.json | asistente.borradores.ofertas_por_dia | 5 |
| ia.json | asistente.borradores.reposiciones_por_dia | 5 |
| importador_starpos.json | equivalencias.prefijos.Ver | "04" |
| importador_starpos.json | equivalencias.prefijos.HU | "05" |
| importador_starpos.json | equivalencias.exactos.01 | "01" |
| importador_starpos.json | equivalencias.exactos.02 | "02" |
| importador_starpos.json | equivalencias.exactos.000000002 | "02" |
| importador_starpos.json | sumar_iva_al_costo | true |
| importador_starpos.json | incluir_inactivos | false |
| importador_starpos.json | actualizar_existentes | false |
| importador_starpos.json | referencia_inicial | 50000 |
| importador_starpos.json | max_archivo_bytes | 10485760 |
| impresora.json | columnas | 48 |
| impresora.json | cajon_pin | 2 |
| rentabilidad.json | margen_alto_pb | 2500 |
| rentabilidad.json | margen_bajo_pb | 1000 |
| rentabilidad.json | gancho_ticket_factor_pb | 13000 |
| rentabilidad.json | frecuencia_corte_pb | 2000 |
| rentabilidad.json | inmovilizado_alta_dias | 60 |
| rentabilidad.json | comision_aviso_dias | 30 |
| rentabilidad.json | comision_aviso_pagos | 10 |
| rentabilidad.json | comision_aviso_pb | 10 |
| salud.json | disco_libre_min_pb | 1000 |
| salud.json | lotes_dias | 3 |
