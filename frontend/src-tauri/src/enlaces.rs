// Enlaces que salen de la caja (I34, ADR 0001): WhatsApp y la ficha de Open
// Food Facts se abren en el navegador de la PC, nunca en esta ventana.
use std::process::{Command, Stdio};
use std::thread;
use std::time::{Duration, Instant};

use tauri::{AppHandle, Manager, Url};

/// Le dice a la página que está en esta ventana y no en un navegador.
pub const MARCA: &str = "window.POS_VENTANA = true;";

/// Lista cerrada: los enlaces que arma el POS y las fichas de Open Food Facts.
const HOSTS: [&str; 6] = [
    "wa.me",
    "web.whatsapp.com",
    "world.openfoodfacts.org",
    "world.openbeautyfacts.org",
    "world.openproductsfacts.org",
    "world.openpetfoodfacts.org",
];

/// Si pasado este tiempo sigue corriendo, el navegador ya está abierto.
/// Tiene que ser menor que la espera de la página (5 s).
const ESPERA: Duration = Duration::from_secs(3);

/// Atiende un pedido de ventana nueva sin frenar la caja y contesta con el
/// evento «pos:enlace». La ventana en blanco (los carteles) no es un enlace:
/// la página ya sabe qué hacer cuando no se abre.
pub fn atender(app: &AppHandle, url: Url) {
    if url.scheme() == "about" {
        return;
    }
    let app = app.clone();
    thread::spawn(move || {
        let abierto = permitido(&url) && abrir("xdg-open", &url, ESPERA);
        if let Some(ventana) = app.get_webview_window("caja") {
            let _ = ventana.eval(format!(
                "window.dispatchEvent(new CustomEvent('pos:enlace', {{ detail: {{ abierto: {abierto} }} }}))"
            ));
        }
    });
}

fn permitido(url: &Url) -> bool {
    url.scheme() == "https"
        && url.port().is_none()
        && url.username().is_empty()
        && url.password().is_none()
        && url.host_str().is_some_and(|h| HOSTS.contains(&h))
}

/// Abre la dirección con `programa`, pasada como argumento y nunca por una
/// shell. Dice si se abrió.
fn abrir(programa: &str, url: &Url, espera: Duration) -> bool {
    let Ok(mut hijo) = Command::new(programa)
        .arg(url.as_str())
        .stdin(Stdio::null())
        .spawn()
    else {
        return false;
    };
    let limite = Instant::now() + espera;
    loop {
        match hijo.try_wait() {
            Ok(Some(estado)) => return estado.success(),
            Err(_) => return false,
            Ok(None) if Instant::now() >= limite => {
                // Se lo espera aparte para no dejar un proceso zombi.
                thread::spawn(move || hijo.wait());
                return true;
            }
            Ok(None) => thread::sleep(Duration::from_millis(50)),
        }
    }
}

#[cfg(test)]
mod pruebas {
    use super::*;
    use std::fs;
    use std::os::unix::fs::PermissionsExt;
    use std::path::PathBuf;
    use std::sync::Mutex;

    /// De a una: escribir un programa mientras otra prueba lanza el suyo puede
    /// dar «archivo ocupado».
    static TURNO: Mutex<()> = Mutex::new(());

    fn url(s: &str) -> Url {
        s.parse().unwrap()
    }

    // RF-44 RF-55 RF-57 RF-90
    #[test]
    fn solo_la_lista_cerrada() {
        for s in [
            "https://wa.me/5491155551234?text=Hola%20%24",
            "https://wa.me/?text=resumen",
            "https://web.whatsapp.com",
            "https://world.openfoodfacts.org/product/779",
            "https://world.openbeautyfacts.org/product/779",
            "https://world.openproductsfacts.org/product/779",
            "https://world.openpetfoodfacts.org/product/779",
        ] {
            assert!(permitido(&url(s)), "{s}");
        }
        for s in [
            "http://wa.me/549",
            "https://wa.me.otro.example/549",
            "https://otro.wa.me/549",
            "https://wa.me@otro.example/",
            "https://usuario:clave@wa.me/",
            "https://wa.me:8443/",
            "https://otro.example/?u=https://wa.me/",
            "http://127.0.0.1:7070/",
            "about:blank",
            "file:///etc/passwd",
            "javascript:alert(1)",
            "whatsapp://send?text=x",
        ] {
            assert!(!permitido(&url(s)), "{s}");
        }
    }

    /// Un programa de prueba en lugar de xdg-open, en una carpeta propia.
    fn programa(nombre: &str, cuerpo: &str) -> (PathBuf, PathBuf) {
        let dir = std::env::temp_dir().join(format!("pos-caja-{}-{nombre}", std::process::id()));
        fs::create_dir_all(&dir).unwrap();
        let ruta = dir.join("abrir.sh");
        fs::write(&ruta, format!("#!/bin/sh\n{cuerpo}\n")).unwrap();
        fs::set_permissions(&ruta, fs::Permissions::from_mode(0o700)).unwrap();
        (ruta, dir)
    }

    #[test]
    fn la_direccion_va_como_un_solo_argumento() {
        let _turno = TURNO.lock().unwrap_or_else(|e| e.into_inner());
        let (ruta, dir) = programa("argumento", r#"printf '%s|%s' "$#" "$1" > "$0.salida""#);
        let u = url("https://wa.me/549?text=$(id);a'b&c=%22d%22");
        let abierto = abrir(ruta.to_str().unwrap(), &u, Duration::from_secs(5));
        let salida = fs::read_to_string(dir.join("abrir.sh.salida")).unwrap_or_default();
        fs::remove_dir_all(&dir).unwrap();
        assert!(abierto);
        assert_eq!(salida, format!("1|{u}"));
    }

    #[test]
    fn avisa_si_no_se_pudo_abrir() {
        let _turno = TURNO.lock().unwrap_or_else(|e| e.into_inner());
        let u = url("https://wa.me/549");
        assert!(!abrir("/no/existe/xdg-open", &u, Duration::from_secs(5)));
        let (ruta, dir) = programa("falla", "exit 3");
        let abierto = abrir(ruta.to_str().unwrap(), &u, Duration::from_secs(5));
        fs::remove_dir_all(&dir).unwrap();
        assert!(!abierto);
    }

    // Algunos xdg-open se quedan vivos mientras el navegador está abierto.
    #[test]
    fn si_sigue_corriendo_se_da_por_abierto() {
        let _turno = TURNO.lock().unwrap_or_else(|e| e.into_inner());
        let (ruta, dir) = programa("sigue", "exec sleep 2");
        let inicio = Instant::now();
        let abierto = abrir(
            ruta.to_str().unwrap(),
            &url("https://wa.me/549"),
            Duration::from_millis(300),
        );
        let tardo = inicio.elapsed();
        fs::remove_dir_all(&dir).unwrap();
        assert!(abierto);
        assert!(tardo < Duration::from_millis(1500), "{tardo:?}");
    }
}
