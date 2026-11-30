// Package usuarios es "Usuarios/PIN" (10.1): el usuario Dueño, el hash del
// PIN y la verificación "requiere PIN" de las acciones sensibles (RF-26 parte
// PC-1, RN-21 mecanismo, RNF-04). T-PC1-04 (b).
//
// El PIN viaja siempre como registro.Secreto y nunca se guarda ni se registra:
// en la base queda solo el pin_hash (Argon2id con un pepper que sale de la
// clave de datos, formato PHC). Usuario no expone el hash.
//
// El bloqueo después de varios intentos fallidos llega en PC-4 (T-PC4-02):
// este paquete no toca intentos_fallidos ni bloqueado_hasta.
package usuarios
