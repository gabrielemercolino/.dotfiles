---
name: diagrams
description: Load when asked to draw a diagram or schema with draw.io. Writes .drawio files and serves them in a local web page.
---

# Draw.io diagrams

Write uncompressed `.drawio` XML files into `/tmp/a0lite-diagrams/` (create the directory if missing).
Only move them to a persistent location when the user explicitly asks.

Minimal skeleton:

```xml
<mxfile host="app.diagrams.net">
  <diagram id="page-1" name="Page-1">
    <mxGraphModel dx="800" dy="600" grid="1" gridSize="10" guides="1" tooltips="1" connect="1" arrows="1" fold="1" page="1" pageScale="1" pageWidth="850" pageHeight="1100">
      <root>
        <mxCell id="0" />
        <mxCell id="1" parent="0" />
        <mxCell id="box1" value="Box" style="rounded=0;whiteSpace=wrap;html=1;" vertex="1" parent="1">
          <mxGeometry x="40" y="40" width="120" height="60" as="geometry" />
        </mxCell>
        <mxCell id="edge1" style="endArrow=classic;html=1;" edge="1" parent="1" source="box1" target="box2">
          <mxGeometry relative="1" as="geometry" />
        </mxCell>
      </root>
    </mxGraphModel>
  </diagram>
</mxfile>
```

Rules:

- One `<diagram>` per page; unique cell ids; every vertex/edge has `parent="1"`.
- Edges reference `source`/`target` ids; give vertices explicit `mxGeometry` so the layout is deterministic.
- After writing or updating files, call `serve_diagrams` and show the user the URL (`http://127.0.0.1:<port>/`).
- `diagrams stop` (command) stops the server; it serves only `127.0.0.1` and reads the directory on each request.
