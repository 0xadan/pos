// Ventana de la caja (ADR 0001, opción Tauri): pantalla completa, sin
// decoraciones, abre http://127.0.0.1:7070/ (lo define tauri.conf.json; se crea
// acá para poder aceptar descargas: sin on_download el CSV no se guarda). No
// expone comandos ni permisos de IPC: toda la lógica está en el backend.
// El backend tiene que estar arrancado antes (orden de arranque: T-PC1-26).
// T-PC1-08 (b).
use tauri::webview::DownloadEvent;
use tauri::{WebviewUrl, WebviewWindowBuilder};

fn main() {
    tauri::Builder::default()
        .setup(|app| {
            let config = &app.config().app.windows[0];
            // Esquema, host y puerto del backend: los de la URL de la ventana.
            let WebviewUrl::External(url_caja) = &config.url else {
                return Err("la URL de la ventana tiene que ser la del backend".into());
            };
            let origen = url_caja.origin();
            WebviewWindowBuilder::from_config(app.handle(), config)?
                // El destino ya viene en la carpeta Descargas, sin pisar
                // archivos (T-PC1-22, RF-64). Solo del backend local.
                .on_download(move |_, evento| match evento {
                    DownloadEvent::Requested { url, .. } => url.origin() == origen,
                    _ => true,
                })
                .build()?;
            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("no se pudo abrir la ventana de la caja");
}
