components {
  id: "debug_camera"
  component: "/main/debug_camera.script"
}
embedded_components {
  id: "camera"
  type: "camera"
  data: "aspect_ratio: 1.0\n"
  "fov: 45.0\n"
  "near_z: -10.0\n"
  "far_z: 10.0\n"
  "orthographic_projection: 1\n"
  ""
}
embedded_components {
  id: "label"
  type: "label"
  data: "size {\n"
  "  x: 100.0\n"
  "  y: 32.0\n"
  "}\n"
  "text: \"Label\"\n"
  "font: \"/builtins/fonts/debug/always_on_top.font\"\n"
  "material: \"/builtins/fonts/debug/always_on_top_font.material\"\n"
  ""
}
