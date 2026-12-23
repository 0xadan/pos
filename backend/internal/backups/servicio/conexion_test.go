// RF-25 RN-21 RNF-04 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (T-PC4-03 a, tanda C).
// Conexión y desconexión de Drive: PIN, device flow con el falso, secretos cifrados con AAD,
// auditoría CONFIGURACION_CAMBIADA, cliente reemplazado, cancelar.
//
// Decisiones de firma (el implementador las respeta o avisa):
//   - Auditoría: una fila CONFIGURACION_CAMBIADA por hecho, con detalle exacto {"ajuste":"<nombre>"}:
//     drive_conectado, drive_cliente_reemplazado (solo si cambió el client_id, después de drive_conectado)
//     y drive_desconectado. Autorizada por el Dueño, en «Caja PC»; nunca con secretos.
//   - Los 3 secretos se escriben juntos al completar el sondeo, nunca antes.
package servicio_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/backups/adaptadores/falso"
	bsqlite "pos/backend/internal/backups/adaptadores/sqlite"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/usuarios"
)

var propositosDrive = []string{"drive.client_id", "drive.client_secret", "drive.refresh_token"}

func (e *entorno) secretosDrive() int {
	e.t.Helper()
	return e.contar("SELECT count(*) FROM secreto WHERE proposito LIKE 'drive.%'")
}

// RF-25 RN-21: con PIN malo no se llama a Google, no se audita ni se guarda nada.
func TestConectar_PinMalo_PIN_RECHAZADO(t *testing.T) {
	e := nuevoEntorno(t)
	cli := &dominio.ClienteOAuth{ClientID: clienteID, ClientSecret: clienteSecreto}
	_, err := e.svc.Conectar(conCaja(t), pinMalo, cli)
	if !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Fatalf("Conectar con PIN malo = %v; quiero ErrPINIncorrecto", err)
	}
	if n := e.drv.Llamadas(falso.OpTodas); n != 0 {
		t.Errorf("llamó %d veces a Google con el PIN rechazado", n)
	}
	if n := len(e.auditorias()); n != 0 {
		t.Errorf("hay %d filas CONFIGURACION_CAMBIADA; quiero 0", n)
	}
	if e.secretosDrive() != 0 {
		t.Error("se guardaron secretos con el PIN rechazado")
	}
	if est, _ := e.svc.Estado(conCaja(t)); est.Conexion != nil {
		t.Error("quedó una conexión en curso con el PIN rechazado")
	}
	if strings.Contains(err.Error(), clienteSecreto) {
		t.Error("el error lleva el client_secret")
	}
	ps := e.aut.pedidos()
	if len(ps) != 1 || ps[0].Accion != auditoria.AccionConfiguracionCambiada || ps[0].DispositivoID != e.caja || ps[0].OperadorID != e.dueno {
		t.Errorf("solicitudes de PIN = %+v; quiero 1 de CONFIGURACION_CAMBIADA del Dueño en «Caja PC»", ps)
	}
}

// RF-25: sin cliente guardado ni enviado no se pide el PIN ni se llama a Google.
func TestConectar_SinCliente_ErrSinCliente(t *testing.T) {
	e := nuevoEntorno(t)
	if _, err := e.svc.Conectar(conCaja(t), pinBueno, nil); !errors.Is(err, servicio.ErrSinCliente) {
		t.Fatalf("Conectar sin cliente = %v; quiero ErrSinCliente", err)
	}
	if e.drv.Llamadas(falso.OpTodas) != 0 || len(e.aut.pedidos()) != 0 {
		t.Error("llamó a Google o pidió el PIN sin tener el cliente")
	}
	for _, cli := range []*dominio.ClienteOAuth{{ClientID: "", ClientSecret: "x"}, {ClientID: clienteID, ClientSecret: ""}} {
		if _, err := e.svc.Conectar(conCaja(t), pinBueno, cli); !errors.Is(err, servicio.ErrSinCliente) {
			t.Errorf("Conectar con cliente incompleto %+v = %v; quiero ErrSinCliente", cli, err)
		}
	}
}

// RNF-04: client_id, client_secret y refresh_token quedan cifrados con la clave de datos y
// el AAD = propósito, juntos o ninguno; la carpeta se crea y se guarda.
func TestConectar_OK_SecretosCifradosConAAD(t *testing.T) {
	e := nuevoEntorno(t)
	cli := &dominio.ClienteOAuth{ClientID: clienteID, ClientSecret: clienteSecreto}
	c, err := e.svc.Conectar(conCaja(t), pinBueno, cli)
	if err != nil {
		t.Fatalf("Conectar = %v", err)
	}
	if c.CodigoUsuario != falso.CodigoUsuario || c.URLVerificacion != falso.URLVerificacion {
		t.Errorf("conexión = %+v; quiero el código %s y la URL %s", c, falso.CodigoUsuario, falso.URLVerificacion)
	}
	if quiero := e.ahora().Add(30 * time.Minute); !c.VenceEn.Equal(quiero) {
		t.Errorf("vence_en = %v; quiero %v (30 min del falso)", c.VenceEn, quiero)
	}
	if est, err := e.svc.Estado(conCaja(t)); err != nil || est.Estado != servicio.ConexionDesconectada || est.Conexion == nil || est.Conexion.CodigoUsuario != falso.CodigoUsuario {
		t.Errorf("Estado en curso = %+v, %v; quiero DESCONECTADA con el código", est, err)
	}

	// 1.er sondeo: pendiente. Nada a medias.
	if ok, err := e.svc.Sondear(conCaja(t)); err != nil || ok {
		t.Fatalf("1.er Sondear = %v, %v; quiero (false, nil)", ok, err)
	}
	if e.secretosDrive() != 0 {
		t.Error("hay secretos guardados antes de completar la conexión")
	}
	if estado, _ := e.conexion(); estado != servicio.ConexionDesconectada {
		t.Errorf("drive_conexion = %s antes de autorizar; quiero DESCONECTADA", estado)
	}

	if ok, err := e.svc.Sondear(conCaja(t)); err != nil || !ok {
		t.Fatalf("2.º Sondear = %v, %v; quiero (true, nil)", ok, err)
	}
	if n := e.secretosDrive(); n != 3 {
		t.Fatalf("secretos de Drive = %d; quiero 3", n)
	}
	quieren := map[string]string{
		"drive.client_id":     clienteID,
		"drive.client_secret": clienteSecreto,
		"drive.refresh_token": falso.RefreshToken,
	}
	for _, p := range propositosDrive {
		valor := e.texto("SELECT valor_cifrado FROM secreto WHERE proposito = ?", p)
		plano, err := e.cifrador.Descifrar(valor, p)
		if err != nil || string(plano) != quieren[p] {
			t.Errorf("%s: descifrado = %q, %v; quiero %q", p, plano, err, quieren[p])
		}
		for _, otro := range propositosDrive {
			if otro != p {
				if _, err := e.cifrador.Descifrar(valor, otro); err == nil {
					t.Errorf("%s se descifra con el AAD de %s", p, otro)
				}
			}
		}
		if _, err := e.cifrador.Descifrar(valor, "otro.proposito"); err == nil {
			t.Errorf("%s se descifra con un AAD ajeno", p)
		}
	}
	v := e.volcado()
	for _, s := range []string{clienteID, clienteSecreto, falso.RefreshToken, falso.AccessToken} {
		if strings.Contains(v, s) {
			t.Errorf("%q aparece en claro en la base", s)
		}
	}
	estado, carpeta := e.conexion()
	if estado != servicio.ConexionConectada || carpeta == "" || e.drv.Carpetas()[carpeta] != falso.NombreCarpeta {
		t.Errorf("conexión = %s carpeta=%q (%v); quiero CONECTADA con la carpeta %q", estado, carpeta, e.drv.Carpetas(), falso.NombreCarpeta)
	}
	if est, _ := e.svc.Estado(conCaja(t)); !est.TieneCliente || est.Estado != servicio.ConexionConectada || est.Conexion != nil {
		t.Errorf("Estado = %+v; quiero CONECTADA, tiene_cliente y sin conexión en curso", est)
	}
	// Reconectar sin enviar el cliente usa el guardado.
	if _, err := e.svc.Conectar(conCaja(t), pinBueno, nil); err != nil {
		t.Errorf("Conectar con el cliente guardado = %v", err)
	}
}

// Un fallo al guardar no deja secretos a medias (se escriben juntos o ninguno).
func TestConectar_AccesoDenegado_NoGuardaNada(t *testing.T) {
	e := nuevoEntorno(t)
	cli := &dominio.ClienteOAuth{ClientID: clienteID, ClientSecret: clienteSecreto}
	if _, err := e.svc.Conectar(conCaja(t), pinBueno, cli); err != nil {
		t.Fatal(err)
	}
	e.drv.FallarProxima(falso.OpSondear, dominio.ErrAccesoDenegado)
	if ok, err := e.svc.Sondear(conCaja(t)); ok || !errors.Is(err, dominio.ErrAccesoDenegado) {
		t.Fatalf("Sondear = %v, %v; quiero (false, ErrAccesoDenegado)", ok, err)
	}
	if e.secretosDrive() != 0 || len(e.auditorias()) != 0 {
		t.Error("quedaron secretos o auditoría tras rechazar el acceso")
	}
	if estado, _ := e.conexion(); estado != servicio.ConexionDesconectada {
		t.Errorf("drive_conexion = %s; quiero DESCONECTADA", estado)
	}
	if _, err := e.svc.Sondear(conCaja(t)); !errors.Is(err, servicio.ErrSinConexion) {
		t.Errorf("Sondear tras el rechazo = %v; quiero ErrSinConexion (la conexión terminó)", err)
	}
}

// RN-21: la conexión audita CONFIGURACION_CAMBIADA (drive_conectado; y
// drive_cliente_reemplazado si cambió el client_id), sin secretos.
func TestConectar_Audita_CONFIGURACION_CAMBIADA(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	fs := e.auditorias()
	if len(fs) != 1 {
		t.Fatalf("filas CONFIGURACION_CAMBIADA = %d; quiero 1", len(fs))
	}
	f := fs[0]
	if f.usuario != e.dueno || f.dispositivo != e.caja || !f.autorizado.Valid || f.autorizado.Int64 != e.dueno {
		t.Errorf("auditoría = %+v; quiero el Dueño en «Caja PC» autorizado por el Dueño", f)
	}
	if got := e.ajustes(); !reflect.DeepEqual(got, []string{"drive_conectado"}) {
		t.Errorf("ajustes = %v; quiero [drive_conectado]", got)
	}

	// Reconectar con el MISMO cliente: solo drive_conectado.
	e.conectar()
	if got := e.ajustes(); !reflect.DeepEqual(got, []string{"drive_conectado", "drive_conectado"}) {
		t.Errorf("ajustes con el mismo cliente = %v; quiero dos drive_conectado", got)
	}

	// Con otro client_id: drive_conectado y después drive_cliente_reemplazado.
	e.conectarCon(otroClienteID)
	quiero := []string{"drive_conectado", "drive_conectado", "drive_conectado", "drive_cliente_reemplazado"}
	if got := e.ajustes(); !reflect.DeepEqual(got, quiero) {
		t.Errorf("ajustes con otro cliente = %v; quiero %v", got, quiero)
	}
	todo := e.texto("SELECT group_concat(accion || entidad || detalle_json, '|') FROM log_auditoria")
	for _, s := range []string{clienteID, otroClienteID, clienteSecreto, falso.RefreshToken, falso.AccessToken} {
		if strings.Contains(todo, s) {
			t.Errorf("%q aparece en log_auditoria", s)
		}
	}
	if strings.Contains(e.log.String(), clienteSecreto) || strings.Contains(e.log.String(), falso.RefreshToken) {
		t.Error("un secreto aparece en el registro (slog)")
	}
}

// RF-25: con otro client_id se limpian el drive_file_id y la carpeta de lo pendiente
// (otra app no ve esos IDs); con el mismo, se conservan.
func TestConectar_OtroClientID_LimpiaIDsPendientes(t *testing.T) {
	armar := func(t *testing.T) (*entorno, int64, string, string) {
		e := nuevoEntorno(t)
		e.conectar()
		id, _ := e.registrar(7)
		e.drv.FallarProxima(falso.OpIniciarSubida, dominio.ErrSinRed)
		e.procesar()
		s := e.subida(id)
		_, carpeta := e.conexion()
		if s.estado != "PENDIENTE" || s.driveFileID == "" || carpeta == "" {
			t.Fatalf("preparación: subida %+v carpeta %q", s, carpeta)
		}
		return e, id, s.driveFileID, carpeta
	}

	t.Run("otro client_id", func(t *testing.T) {
		e, id, fid, carpeta := armar(t)
		e.conectarCon(otroClienteID)
		s := e.subida(id)
		if s.driveFileID != "" || s.estado != "PENDIENTE" {
			t.Errorf("subida = %+v; quiero PENDIENTE con drive_file_id limpio (era %q)", s, fid)
		}
		if _, nueva := e.conexion(); nueva == "" || nueva == carpeta {
			t.Errorf("carpeta_id = %q; quiero una carpeta nueva (era %q)", nueva, carpeta)
		}
	})
	// B9: tras desconectar puede entrar otra cuenta de Google. La carpeta se conserva: si no es suya, se crea otra al subir.
	t.Run("desconectada y vuelta a conectar", func(t *testing.T) {
		e, id, fid, carpeta := armar(t)
		if err := e.svc.Desconectar(conCaja(t), pinBueno); err != nil {
			t.Fatal(err)
		}
		e.conectarCon(clienteID)
		if s := e.subida(id); s.driveFileID != "" || s.estado != "PENDIENTE" {
			t.Errorf("subida = %+v; quiero PENDIENTE con drive_file_id limpio (era %q)", s, fid)
		}
		if _, c := e.conexion(); c != carpeta {
			t.Errorf("carpeta_id = %q; quiero conservar %q", c, carpeta)
		}
	})
	// Lo mismo cuando Google pidió autorizar de nuevo, sin haber tocado «Desconectar».
	t.Run("vuelta a autorizar", func(t *testing.T) {
		e, id, fid, _ := armar(t)
		if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE drive_conexion SET estado = 'REAUTORIZAR' WHERE id = 1"); err != nil {
			t.Fatal(err)
		}
		e.conectarCon(clienteID)
		if s := e.subida(id); s.driveFileID != "" || s.estado != "PENDIENTE" {
			t.Errorf("subida = %+v; quiero PENDIENTE con drive_file_id limpio (era %q)", s, fid)
		}
	})
	t.Run("mismo client_id", func(t *testing.T) {
		e, id, fid, _ := armar(t)
		e.conectarCon(clienteID)
		if s := e.subida(id); s.driveFileID != fid {
			t.Errorf("drive_file_id = %q; quiero conservar %q con el mismo cliente", s.driveFileID, fid)
		}
	})
}

// RF-25 autorización: Cancelar descarta la conexión; una nueva cancela la anterior; el
// device_code nunca se guarda en la base.
func TestConectar_Cancelar_Y_NuevoCancelaAnterior(t *testing.T) {
	e := nuevoEntorno(t)
	cli := &dominio.ClienteOAuth{ClientID: clienteID, ClientSecret: clienteSecreto}

	if _, err := e.svc.Conectar(conCaja(t), pinBueno, cli); err != nil {
		t.Fatal(err)
	}
	primero := e.drv.UltimoDeviceCode()
	e.svc.Cancelar()
	if _, err := e.svc.Sondear(conCaja(t)); !errors.Is(err, servicio.ErrSinConexion) {
		t.Errorf("Sondear tras Cancelar = %v; quiero ErrSinConexion", err)
	}
	if est, _ := e.svc.Estado(conCaja(t)); est.Conexion != nil {
		t.Error("Estado muestra una conexión tras Cancelar")
	}

	if _, err := e.svc.Conectar(conCaja(t), pinBueno, cli); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Conectar(conCaja(t), pinBueno, cli); err != nil {
		t.Fatal(err)
	}
	ultimo := e.drv.UltimoDeviceCode()
	if ultimo == primero || e.drv.Llamadas(falso.OpPedirCodigo) != 3 {
		t.Fatalf("códigos pedidos = %d, último %q; quiero 3 y distinto del primero %q", e.drv.Llamadas(falso.OpPedirCodigo), ultimo, primero)
	}
	// Se sondea solo con el código nuevo: el viejo está cancelado.
	if _, err := e.svc.Sondear(conCaja(t)); err != nil {
		t.Fatalf("1.er Sondear = %v", err)
	}
	if ok, err := e.svc.Sondear(conCaja(t)); err != nil || !ok {
		t.Fatalf("2.º Sondear = %v, %v; quiero (true, nil)", ok, err)
	}
	v := e.volcado()
	for _, dc := range []string{primero, ultimo, falso.DeviceCodePrefijo} {
		if strings.Contains(v, dc) {
			t.Errorf("el device_code %q quedó guardado en la base", dc)
		}
	}
}

// RF-25 RN-21: Desconectar pide PIN, revoca el token si hay red (si no, sigue igual),
// borra los 3 secretos, queda DESCONECTADA, audita y deja lo pendiente PENDIENTE.
func TestDesconectar_Pin_Revoca_BorraSecretos_Audita(t *testing.T) {
	armar := func(t *testing.T) (*entorno, int64) {
		e := nuevoEntorno(t)
		e.conectar()
		id, _ := e.registrar(7)
		return e, id
	}

	t.Run("PIN malo no cambia nada", func(t *testing.T) {
		e, _ := armar(t)
		if err := e.svc.Desconectar(conCaja(t), pinMalo); !errors.Is(err, usuarios.ErrPINIncorrecto) {
			t.Fatalf("Desconectar con PIN malo = %v; quiero ErrPINIncorrecto", err)
		}
		if estado, _ := e.conexion(); estado != servicio.ConexionConectada || e.secretosDrive() != 3 || len(e.drv.Revocados()) != 0 {
			t.Error("el PIN malo cambió la conexión, borró secretos o revocó el token")
		}
		if got := e.ajustes(); !reflect.DeepEqual(got, []string{"drive_conectado"}) {
			t.Errorf("ajustes = %v; quiero solo drive_conectado", got)
		}
	})

	t.Run("con red revoca el token", func(t *testing.T) {
		e, id := armar(t)
		if err := e.svc.Desconectar(conCaja(t), pinBueno); err != nil {
			t.Fatalf("Desconectar = %v", err)
		}
		if got := e.drv.Revocados(); len(got) != 1 || got[0] != falso.RefreshToken {
			t.Errorf("revocados = %v; quiero [el refresh token]", got)
		}
		verificarDesconexion(t, e, id)
	})

	t.Run("sin red igual desconecta", func(t *testing.T) {
		e, id := armar(t)
		e.drv.SinRed(true)
		if err := e.svc.Desconectar(conCaja(t), pinBueno); err != nil {
			t.Fatalf("Desconectar sin red = %v; quiero nil", err)
		}
		if len(e.drv.Revocados()) != 0 {
			t.Error("figura revocado sin red")
		}
		verificarDesconexion(t, e, id)
	})
}

func verificarDesconexion(t *testing.T, e *entorno, backupID int64) {
	t.Helper()
	if estado, _ := e.conexion(); estado != servicio.ConexionDesconectada {
		t.Errorf("drive_conexion = %s; quiero DESCONECTADA", estado)
	}
	if n := e.secretosDrive(); n != 0 {
		t.Errorf("quedan %d secretos de Drive", n)
	}
	if got := e.ajustes(); !reflect.DeepEqual(got, []string{"drive_conectado", "drive_desconectado"}) {
		t.Errorf("ajustes = %v; quiero [drive_conectado drive_desconectado]", got)
	}
	if s := e.subida(backupID); s.estado != "PENDIENTE" {
		t.Errorf("subida = %+v; quiero PENDIENTE (sale al reconectar)", s)
	}
	e.drv.ReiniciarLlamadas()
	e.reloj.Avanzar(time.Hour)
	if e.procesar() || e.drv.Llamadas(falso.OpTodas) != 0 {
		t.Error("el subidor llamó a Drive estando desconectado")
	}
	if est, _ := e.svc.Estado(conCaja(t)); est.Estado != servicio.ConexionDesconectada {
		t.Errorf("Estado = %+v; quiero DESCONECTADA", est)
	}
	// Al reconectar (vuelve internet), lo pendiente sale.
	e.drv.SinRed(false)
	e.conectar()
	e.procesar()
	if s := e.subida(backupID); s.estado != "SUBIDO" {
		t.Errorf("subida tras reconectar = %+v; quiero SUBIDO", s)
	}
}

// RF-25: reconectar con una subida larga en vuelo guarda los secretos y deja
// CONECTADA sin esperar a que la subida termine (el refresh token no queda
// solo en memoria); la limpieza espera a la pasada y la subida queda SUBIDO.
func TestConectar_ConSubidaEnVuelo_GuardaSinEsperar(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	id, _ := e.registrar(7)

	dentro, soltar := make(chan struct{}), make(chan struct{})
	var una sync.Once
	e.drv.GanchoSubirTrozo(func() {
		una.Do(func() { close(dentro) })
		<-soltar
	})
	subio := make(chan struct{})
	go func() {
		defer close(subio)
		_, _ = e.svc.ProcesarSiguiente(conCaja(t))
	}()
	select {
	case <-dentro:
	case <-time.After(5 * time.Second):
		t.Fatal("la subida no llegó a enviar el trozo")
	}

	if _, err := e.svc.Conectar(conCaja(t), pinBueno, &dominio.ClienteOAuth{ClientID: otroClienteID, ClientSecret: clienteSecreto}); err != nil {
		t.Fatalf("Conectar = %v", err)
	}
	if ok, err := e.svc.Sondear(conCaja(t)); err != nil || ok {
		t.Fatalf("1.er Sondear = %v, %v", ok, err)
	}
	fin := make(chan error, 1)
	go func() {
		ok, err := e.svc.Sondear(conCaja(t))
		if err == nil && !ok {
			err = errors.New("Sondear = false")
		}
		fin <- err
	}()
	guardado := func() bool { return slices.Contains(e.ajustes(), "drive_cliente_reemplazado") }
	for limite := time.Now().Add(5 * time.Second); !guardado(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(limite) {
			t.Fatal("los secretos no se guardaron mientras la subida seguía en vuelo")
		}
	}
	if estado, _ := e.conexion(); estado != "CONECTADA" {
		t.Errorf("estado = %q; quiero CONECTADA", estado)
	}

	close(soltar)
	select {
	case err := <-fin:
		if err != nil {
			t.Fatalf("Sondear = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Sondear quedó trabado")
	}
	<-subio
	if s := e.subida(id); s.estado != "SUBIDO" {
		t.Errorf("subida = %+v; quiero SUBIDO", s)
	}
}

// H5 PC-4: el apagado cancela la conexión en curso y espera al sondeo automático.
func TestDetener_EsperaAlSondeoAutomatico(t *testing.T) {
	e := nuevoEntorno(t)
	svc := servicio.Nuevo(servicio.Deps{
		Base: e.base, Reloj: e.reloj, Auditoria: auditoria.NuevoServicio(e.reloj, e.base, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...),
		Autorizador: e.aut, Repo: bsqlite.NuevoRepositorio(), Secretos: bsqlite.NuevoSecretos(e.cifrador),
		Auth: e.drv, Archivos: e.drv, DirBackups: e.dirBackups, DuenoID: e.dueno,
		SondeoAutomatico: true,
	})
	cli := &dominio.ClienteOAuth{ClientID: clienteID, ClientSecret: clienteSecreto}
	if _, err := svc.Conectar(conCaja(t), pinBueno, cli); err != nil {
		t.Fatalf("Conectar = %v", err)
	}
	hecho := make(chan struct{})
	go func() { svc.Detener(); close(hecho) }()
	select {
	case <-hecho:
	case <-time.After(5 * time.Second):
		t.Fatal("Detener no volvió: el sondeo automático sigue en marcha")
	}
	if est, _ := svc.Estado(conCaja(t)); est.Conexion != nil {
		t.Error("quedó una conexión en curso después de Detener")
	}
	if n := e.drv.Llamadas(falso.OpSondear); n != 0 {
		t.Errorf("sondeó %d veces después de Detener; quiero 0", n)
	}
}
