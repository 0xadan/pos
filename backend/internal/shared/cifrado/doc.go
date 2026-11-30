// Package cifrado es la cripto local del POS (10.1 "Cifrado", RNF-04): la
// clave de datos, el cifrado AES-256-GCM de secretos, las subclaves HKDF y la
// derivación Argon2id desde la frase del Dueño.
//
// No es un puerto: es local, puro y sin red, así que no tiene adaptador
// falso. Las pruebas de los consumidores usan ClaveAleatoria.
package cifrado
