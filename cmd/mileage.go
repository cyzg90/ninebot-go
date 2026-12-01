package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"ninecli/internal/api"
)

var mileageCmd = &cobra.Command{
	Use:   "mileage SN",
	Short: "Show the vehicle's all-time odometer (app total mileage)",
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
		m, err := cl.VehicleInfo(args[0])
		if err != nil {
			return err
		}
		if !api.IsBizSuccess(m) {
			return fmt.Errorf("mileage failed: %s", bizMsg(m))
		}
		data := firstObject(m["data"])
		if flagJSON {
			printJSON(data)
			return nil
		}
		fmt.Printf("%s «%s»\n", args[0], strField(data, "vehicle_name"))
		fmt.Printf("  总里程 : %v km\n", numField(data, "total_mileage"))
		if vin := strField(data, "identification_number"); vin != "" {
			fmt.Printf("  车架号 : %s\n", vin)
		}
		if trail, ok := data["latest_trail"].(map[string]any); ok {
			if km := numField(trail, "mileage"); km > 0 {
				fmt.Printf("  最近骑行: %.1f m  最高 %v km/h\n", km, strField(trail, "speed_kmh"))
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(mileageCmd)
}
