# Joyous

Joyous is a Linux controller tester built in Go with puregotk and Libadwaita.

- **Diagram** shows a live SVG for gamepads, flight sticks, throttles, HOTAS units, and flight yokes. It recognizes Xbox-, PlayStation-, and Switch-style gamepads. The controller picker also offers a combined HOTAS view when exactly one flight stick and one throttle are available.
- **Raw Inputs** lists every button, absolute axis, and relative axis exposed by the selected Linux evdev device. Absolute axes show the driver’s reported range and current integer value. Buttons show the evdev value, usually 0 for released and 1 for pressed, with 2 for repeat. Relative axes show the most recent delta once an event arrives.

Joyous detects connections and disconnections automatically. Diagram layouts are inferred from device names and Linux input capabilities, so their control positions are approximate. Recognized touchpad and motion-sensor nodes are listed under their gamepad in Raw Inputs.

For flight hardware, Diagram provides dedicated interactive layouts for the **VKB Gunfighter** (MCG Ultimate, MCG/MCG Pro, SCG Kosmosima Right & Left, KG12, and F-14 grips, with a **Gunfighter grip** selector), the **VKB STECS Throttle System** (Mini, Mini Plus with ATEM, Standard with STEM, and Max with ATEM + STEM, with a **STECS variant** selector), the **Saitek/Logitech X-52 and X-52 Pro** (with live MFD, base toggles, rotaries, and mode indicators), and the **Thrustmaster TWCS** linear sliding rail throttle (standalone or paired). Generic flight sticks and throttles show live gimbal reticles, up to four reported hats, and panels for buttons and extra axes. Expand **Throttle levers** to choose which axes drive the one- or two-lever drawing.

## Run

With Nix, run or install Joyous from this checkout.

```sh
nix run .#joyous
nix profile add .#joyous
```

The package includes an application launcher and icon.

### Run from source

Install Go 1.25 or later, GTK 4.8 or later, Libadwaita 1.4 or later, Graphene, and the GdkPixbuf SVG loader (usually supplied by librsvg). Joyous needs read access to the controller’s `/dev/input/event*` node. Most local desktop sessions grant this for recognized controllers.

```sh
CGO_ENABLED=0 go run .
```

On NixOS, start it with the libraries available to puregotk.

```sh
nix-shell -p go pkg-config gtk4 libadwaita glib gdk-pixbuf graphene librsvg \
  --run 'CGO_ENABLED=0 go run .'
```

To build a binary, run `CGO_ENABLED=0 go build -o joyous .` in the same environment.
