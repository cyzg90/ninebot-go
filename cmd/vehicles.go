package cmd

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/spf13/cobra"

	"ninecli/internal/api"
	"ninecli/internal/config"
)

var vehiclesCmd = &cobra.Command{
	Use:   "vehicles",
	Short: "List owned + shared vehicles",
	RunE: func(c *cobra.Command, args []string) error {
		cl, d, err := newBusinessForCmd()
		if err != nil {
			return err
		}
		tok, _ := d.LoadTokens()
		if tok == nil {
			return fmt.Errorf("not logged in")
		}
		if err := ensureBusinessUID(cl, d, tok); err != nil {
			return err
		}
		m, err := cl.MyVehicle()
		if err != nil {
			return err
		}
		if !api.IsBizSuccess(m) {
			return fmt.Errorf("vehicles failed: %s", bizMsg(m))
		}
		vs := vehicleRows(m)
		_ = d.SaveVehicleCache(vs)
		if flagJSON {
			printJSON(listPayload(m))
			return nil
		}
		for _, v := range vs {
			perm := "owned"
			if v.Shared {
				perm = "shared"
			}
			fmt.Printf("- %s  %s  «%s»  [%s]\n", v.SN, v.Product, v.Name, perm)
		}
		return nil
	},
}

var statusCmd = &cobra.Command{
	Use:   "status SN",
	Short: "Show vehicle status (location, battery, lock, signal, speed, location delay)",
	Args:  cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		cl, d, err := newBusinessForCmd()
		if err != nil {
			return err
		}
		tok, _ := d.LoadTokens()
		if tok == nil {
			return fmt.Errorf("not logged in")
		}
		if err := ensureBusinessUID(cl, d, tok); err != nil {
			return err
		}
		ctx, cancel := context.WithCancel(c.Context())
		defer cancel()
		telemetry := make(chan map[string]any, 1)
		go func() {
			m, err := cl.VehicleStatus(ctx, args[0])
			if err != nil || !api.IsBizSuccess(m) {
				telemetry <- nil
				return
			}
			data, _ := m["data"].(map[string]any)
			telemetry <- data
		}()
		m, err := cl.DesktopComponent(args[0])
		if err != nil {
			return err
		}
		if !api.IsBizSuccess(m) {
			return fmt.Errorf("status failed: %s", bizMsg(m))
		}
		obj := firstObject(m["data"])
		addTelemetry(obj, <-telemetry)
		if flagJSON {
			printJSON(obj)
			return nil
		}
		writeStatus(c.OutOrStdout(), args[0], obj)
		return nil
	},
}

func addTelemetry(obj, data map[string]any) {
	sq, _ := data["SQ"].(map[string]any)
	obj["gsm"] = sq["GSM"]
	obj["gnss"] = sq["GNSS"]
	obj["speed"] = data["curspeed"]
	obj["delay"] = sq["loc_delay_seconds"]
}

func statusValue(v any, unit string) string {
	if v == nil || v == "" {
		return "-"
	}
	return fmt.Sprint(v) + unit
}

func statusRange(obj map[string]any) string {
	if v := obj["range"]; v != nil && v != "" {
		meters, err := strconv.ParseFloat(fmt.Sprint(v), 64)
		if err == nil {
			return statusValue(meters/1000, "km")
		}
	}
	km, err := strconv.ParseFloat(fmt.Sprint(obj["estimate_mileage"]), 64)
	if err != nil {
		return "-"
	}
	return statusValue(km, "km")
}

func writeStatus(w io.Writer, sn string, obj map[string]any) {
	fmt.Fprintf(w, "%s «%s»\n", sn, strField(obj, "ble_name"))
	if loc, ok := obj["loc"].(map[string]any); ok {
		fmt.Fprintf(w, "  location: lat=%v lon=%v  (lock=%v)\n", loc["lat"], loc["lon"], loc["lock"])
	}
	fmt.Fprintf(w, "  battery=%v%%   range=%s   charging=%v\n", obj["dump_energy"], statusRange(obj), obj["charging"])
	fmt.Fprintf(w, "  gsm=%s   gnss=%s   speed=%s   delay=%s\n", statusValue(obj["gsm"], ""), statusValue(obj["gnss"], ""), statusValue(obj["speed"], "km/h"), statusValue(obj["delay"], "s"))
	if pwr, ok := obj["pwr"]; ok {
		fmt.Fprintf(w, "  pwr=%v\n", pwr)
	}
}

// listPayload returns the vehicle array of a business envelope.
func listPayload(m map[string]any) any {
	if l, ok := m["data"].([]any); ok {
		return l
	}
	return []any{}
}

// firstObject returns the leading object of a `data` value that is either an
// array (status) or an object (battery, travel).
func firstObject(v any) map[string]any {
	switch t := v.(type) {
	case map[string]any:
		return t
	case []any:
		for _, e := range t {
			if m, ok := e.(map[string]any); ok {
				return m
			}
		}
	}
	return map[string]any{}
}

// vehicleRows maps a my-vehicle envelope onto the local cache shape. The
// gateways key the serial as `wnumber` and the nickname as `ble_name`.
func vehicleRows(m map[string]any) []config.CachedVehicle {
	var out []config.CachedVehicle
	seen := map[string]bool{}
	items, _ := m["data"].([]any)
	for _, it := range items {
		vm, ok := it.(map[string]any)
		if !ok {
			continue
		}
		sn := firstNonEmpty(strField(vm, "wnumber"), strField(vm, "sn"), strField(vm, "sn9bot"),
			strField(vm, "serial_num"))
		if sn == "" || seen[sn] {
			continue
		}
		seen[sn] = true
		out = append(out, config.CachedVehicle{
			SN: sn,
			Name: firstNonEmpty(strField(vm, "ble_name"), strField(vm, "device_name"),
				strField(vm, "name"), strField(vm, "alias")),
			Product: firstNonEmpty(strField(vm, "vehicle_name"), strField(vm, "product"),
				strField(vm, "product_name")),
			Shared: numField(vm, "is_common_user") == 1,
		})
	}
	return out
}

func init() {
	rootCmd.AddCommand(vehiclesCmd)
	rootCmd.AddCommand(statusCmd)
}
