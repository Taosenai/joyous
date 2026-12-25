{
  lib,
  stdenv,
  buildGoModule,
  desktop-file-utils,
  wrapGAppsHook4,
  gtk4,
  libadwaita,
  glib,
  gdk-pixbuf,
  graphene,
  librsvg,
  adwaita-icon-theme,
}:

buildGoModule {
  pname = "joyous";
  version = "0.1.0";

  src = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.unions [
      ./go.mod
      ./go.sum
      ./data
      ./internal
      ./style.css
      (lib.fileset.fileFilter (file: file.hasExt "go") ./.)
    ];
  };
  vendorHash = "sha256-jJpIvIDCQ7U1a6Zus5HcSaCGU5b0a2FEuAK0Mm5no3g=";

  env.CGO_ENABLED = "0";
  ldflags = [ "-I=${stdenv.cc.bintools.dynamicLinker}" ];

  nativeBuildInputs = [
    desktop-file-utils
    wrapGAppsHook4
  ];
  buildInputs = [
    gtk4
    libadwaita
    glib
    gdk-pixbuf
    graphene
    librsvg
    adwaita-icon-theme
  ];

  postInstall = ''
    app_id=io.github.joyous.Joyous
    desktop-file-validate "data/$app_id.desktop"
    install -Dm644 "data/$app_id.desktop" "$out/share/applications/$app_id.desktop"
    install -Dm644 "data/$app_id.svg" "$out/share/icons/hicolor/scalable/apps/$app_id.svg"
  '';

  # Puregotk resolves these libraries at runtime.
  preFixup = ''
    gappsWrapperArgs+=(
      --set PUREGOTK_GTK_PATH ${lib.getLib gtk4}/lib/libgtk-4.so.1
      --set PUREGOTK_GDK_PATH ${lib.getLib gtk4}/lib/libgtk-4.so.1
      --set PUREGOTK_ADW_PATH ${lib.getLib libadwaita}/lib/libadwaita-1.so.0
      --set PUREGOTK_GLIB_PATH ${lib.getLib glib}/lib/libglib-2.0.so.0
      --set PUREGOTK_GIO_PATH ${lib.getLib glib}/lib/libgio-2.0.so.0
      --set PUREGOTK_GOBJECT_PATH ${lib.getLib glib}/lib/libgobject-2.0.so.0
      --set PUREGOTK_GDKPIXBUF_PATH ${lib.getLib gdk-pixbuf}/lib/libgdk_pixbuf-2.0.so.0
      --set PUREGOTK_GRAPHENE_PATH ${lib.getLib graphene}/lib/libgraphene-1.0.so.0
    )
  '';

  meta = {
    description = "Libadwaita joystick, throttle, and gamepad tester";
    mainProgram = "joyous";
    platforms = [ "x86_64-linux" "aarch64-linux" ];
  };
}
