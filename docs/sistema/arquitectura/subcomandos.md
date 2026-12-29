# Subcomandos de `pos-server`

El mismo programa que sirve la caja tiene comandos para usar por terminal. Leelo si vas a agregar uno o si
un guion de instalación llama a alguno. Sin argumentos arranca el servidor; con uno desconocido muestra la
ayuda. Se eligen en la función `main` de `backend/cmd/server/main.go`.

## Por qué existen

Hay cosas que no pueden depender de la pantalla: cargar el primer PIN, recuperar el sistema cuando no
arranca, actualizar o firmar un paquete. Casi siempre los llama un guion de `scripts/`, no una persona.
Los que piden un PIN, una frase o una clave los leen sin mostrarlos y exigen una terminal de verdad.

## La lista

| Subcomando | Para qué | Pide | Archivo |
| :--- | :--- | :--- | :--- |
| `version` | Muestra la versión | | `main.go` |
| `dueno-pin` | Carga el primer PIN del Dueño; si ya hay uno, no lo cambia | El PIN nuevo, dos veces | `duenopin.go` |
| `dueno-pin restablecer` | Pone un PIN nuevo si se olvidó | La frase y el PIN nuevo, dos veces | `restablecerpin.go` |
| `crear-backup` | Hace una copia ahora; si no pudo, dice por qué y «No se hizo la copia.» | PIN, y la frase si no está cargada | `crearbackup.go` |
| `restaurar-backup` | Reemplaza todo por lo que hay en una copia; con `--volver-atras`, después de una actualización | Frase, PIN si ya había una instalación, y confirmaciones si se pierde algo | `restaurarbackup.go` |
| `actualizar-guardia` | Acompaña una actualización: copia previa y vuelta atrás | PIN y frase | `actualizacion.go` |
| `revisar-modo-arca` | Dice si la base acepta el modo de `POS_ARCA`; no escribe nada | | `arca.go` |
| `llm-clave` | Guarda la clave de la IA; con `borrar`, la saca | La clave y el PIN; para borrar, solo el PIN | `llmclave.go` |
| `prueba-impresora` | Imprime una página de prueba; con `cajon`, abre el cajón | PIN solo con `cajon` | `pruebaimpresora.go` |
| `diagnostico` | Revisa la PC; con `imprimir`, además manda la página de prueba | | `diagnostico.go` |
| `firma-clave nueva` | Crea la clave con la que se firman las actualizaciones | Una contraseña | `firma.go` |
| `firmar-paquete` | Firma un paquete | Esa contraseña | `firma.go` |
| `verificar-paquete` | Controla la firma de un paquete | | `firma.go` |
| `homologacion` | Corre pruebas contra homologación, el ARCA de prueba | `POS_ARCA=homologacion`, un certificado, un CUIT y un punto de venta, por opciones | `homologacion.go` |

«La frase» es la contraseña de las copias, que eligió el Dueño. No es el PIN. Si todavía no hay una cargada, se
escribe dos veces.

Hay uno más, para preparar los datos de las pruebas de pantalla (`semilla_e2e.go`). Solo existe si se
compila con la etiqueta `e2e`; el programa que se instala no lo tiene.

## Cuáles tocan la base del local

- **La abren y la migran**, con la misma función que el servidor (`inicializar`): `dueno-pin`,
  `dueno-pin restablecer`, `crear-backup`, `actualizar-guardia`, `llm-clave` y `prueba-impresora cajon`.
- **La reemplazan:** `restaurar-backup`, y `actualizar-guardia` si hay que volver atrás.
- **La lee sin migrar:** `revisar-modo-arca`.
- **No la abren:** `version`, `prueba-impresora` sin `cajon`, `diagnostico`, los tres de firma y
  `homologacion`. `diagnostico` mide con una base temporal que después borra, y `homologacion` usa una
  propia en la carpeta que se le indica.

`restaurar-backup` toma el puerto del servidor antes de hacer nada. Si la caja está prendida, corta sin
tocar nada: seguiría cobrando sobre la base vieja. Los guiones `scripts/restaurar.sh` y
`scripts/volver-atras.sh` paran el servicio y lo vuelven a prender.

## La actualización

`scripts/actualizar.sh` corre `actualizar-guardia` **de la versión que está instalada**, y se hablan por dos
archivos de paso (FIFO). El guardia valida el PIN y la frase, hace la copia previa y se queda esperando con
la frase en memoria. Si la versión nueva no levanta, el guion le pide revertir y puede restaurar la copia
sin volver a preguntar.

```mermaid
sequenceDiagram
  participant A as actualizar.sh
  participant G as actualizar-guardia
  G->>A: AUTORIZADO
  A->>G: RESPALDAR
  G->>A: LISTO y la ruta de la copia
  alt la versión nueva anda
    A->>G: CONFIRMAR
  else no levanta
    A->>G: REVERTIR
    G->>A: REVERTIDO
  end
```

Si `REVERTIDO` no llega, el guion deja la caja apagada y pide correr `scripts/volver-atras.sh`.

## Códigos de salida

0 si salió bien y 1 si falló. `diagnostico` usa además el 2, para distinguir un error de uso o de
configuración de una falla encontrada en la PC.

## Para agregar uno

1. Una función `run…` en su archivo, que reciba el entorno, el lector de la terminal y las salidas. Así
   se prueba sin terminal.
2. Un caso en `main` y su renglón en `txtUso`.
3. Si abre la base, `inicializar`. Si no puede convivir con el servidor, tomar el puerto como hace
   `runRestaurarBackup`.
4. Si es una acción sensible, PIN y auditoría: `.claude/rules/seguridad.md`.
