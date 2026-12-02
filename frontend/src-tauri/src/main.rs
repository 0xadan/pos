// Ventana de la caja (ADR 0001, opción Tauri): pantalla completa, sin
// decoraciones, abre http://127.0.0.1:7070/ (lo define tauri.conf.json). No
// expone comandos ni permisos de IPC: toda la lógica está en el backend.
// El backend tiene que estar arrancado antes (orden de arranque: T-PC1-26).
// T-PC1-08 (b).
fn main() {
    tauri::Builder::default()
        .run(tauri::generate_context!())
        .expect("no se pudo abrir la ventana de la caja");
}
