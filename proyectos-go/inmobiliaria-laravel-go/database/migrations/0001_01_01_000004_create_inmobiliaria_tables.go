package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInmobiliariaTables(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("role").Default("agente")
		table.String("api_token").Length(64).Nullable().Unique()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "provincias", func(table *schema.Blueprint) {
		table.ID()
		table.String("nombre").Unique()
		table.String("codigo_ine").Length(2).Unique()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "ciudades", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("provincia_id").References("provincias").CascadeOnDelete()
		table.String("nombre")
		table.String("codigo_postal").Length(5)
		table.Timestamps()

		table.Index("provincia_id", "nombre")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "inmuebles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("ciudad_id").References("ciudades").CascadeOnDelete()
		table.String("referencia_catastral").Length(20).Unique()
		table.String("titulo")
		table.Text("descripcion").Nullable()
		table.String("tipo").Default("piso")
		table.String("operacion").Default("venta")
		table.BigInteger("precio")
		table.Integer("metros_cuadrados")
		table.Integer("habitaciones").Default(2)
		table.Boolean("disponible").Default(true)
		table.Timestamps()

		table.Index("ciudad_id", "operacion", "precio")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "perfiles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("inmueble_id").Unique().References("inmuebles").CascadeOnDelete()
		table.String("certificado_energetico").Length(2).Default("C")
		table.String("orientacion").Default("sur")
		table.Boolean("garaje").Default(false)
		table.Boolean("ascensor").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "ofertas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("inmueble_id").References("inmuebles").CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.BigInteger("importe")
		table.String("estado").Default("pendiente")
		table.Text("comentario").Nullable()
		table.Timestamps()

		table.Index("inmueble_id", "estado")
	})
}
