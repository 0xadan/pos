package servicio

import (
	"context"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// AnotarRestauracionProbada apaga el aviso mensual (RF-25) cuando el Duenio probo restaurar en otra PC: aca no se
// comprueba nada, lo declara el con su PIN y queda auditado. Una restauracion hecha en esta PC se anota sola.
func (s *Servicio) AnotarRestauracionProbada(ctx context.Context, pin registro.Secreto) error {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return ErrSinDispositivo
	}
	usuario := operador.ID(ctx, s.d.DuenoID)
	a, err := s.d.Autorizador.RequierePIN(ctx, usuarios.Solicitud{
		Accion: auditoria.AccionConfiguracionCambiada, OperadorID: usuario, DispositivoID: disp.ID, PIN: pin, SiemprePIN: true,
	})
	if err != nil {
		return err
	}
	if err := s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := s.d.Auditoria.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: usuario, AutorizadoPor: &a.AutorizadoPor, DispositivoID: disp.ID,
			Accion: auditoria.AccionConfiguracionCambiada, Entidad: "restauracion_prueba", Detalle: map[string]any{"ajuste": "probada_en_otra_pc"},
		})
		return err
	}); err != nil {
		return err
	}
	return s.d.AnotarPrueba(s.d.Reloj.Ahora())
}
