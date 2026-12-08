# 0026 — Formato local de backup cifrado

- Estado: aceptada (2026-12-08)
- Tarea: T-PC1-25
- Requisitos: RF-25, RN-07, RNF-11, CP-44

## Contexto
El POS necesita una copia local consistente al confirmar el Cierre Z y una restauración íntegra en una PC nueva. La clave de datos no debe quedar fuera de la clave protegida por la frase del Dueño.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| Archivo binario cifrado con cabecera y payload autenticado | Una sola copia portable; integridad GCM; metadatos mínimos | Formato propio que hay que versionar |
| Carpeta comprimida sin cifrado | Simple | Expone datos y secretos |
| Google Drive incluido en PC-1 | Copia remota inmediata | Fuera de alcance de PC-1; depende de PC-4 |

## Decisión
Usar un archivo `POS-BKP/1` con cabecera versionada, Argon2id para derivar la clave desde la frase, AES-256-GCM para envolver la clave de datos y cifrar el tar con snapshot, config y plantillas. Crear el backup de forma síncrona después del commit del Cierre Z. Restaurar exige PIN y frase; reemplaza base, config y secretos con rollback global.

## Consecuencias
- No hace falta migración SQL.
- No se implementa Google Drive en esta tarea.
- La restauración física en otra PC queda para la validación final.
- Cambios en `CLAUDE.md`: ninguno.

## Cómo se revierte
Mantener los paquetes anteriores. Restaurar una versión anterior con su frase mientras el servidor está detenido. Los formatos deben conservar la versión en la cabecera y los lectores antiguos no tienen que aceptar versiones nuevas.
