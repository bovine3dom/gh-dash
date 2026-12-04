const colorPattern =
  "^(terminal-default|#([a-fA-F0-9]{6}|[a-fA-F0-9]{3})|([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5]))$";

export function GET() {
  return new Response(
    JSON.stringify({
      $schema: "https://json-schema.org/draft/2020-12/schema",
      $id: "color.schema.json",
      title: "Color",
      description:
        "Represents a hex color like `#a3c` or `#aa33cc`, an ANSI color index from `0` to `255`, or `terminal-default` for the terminal's default color.",
      type: "string",
      format: "color",
      pattern: colorPattern,
      example: "#aa33cc",
    }),
  );
}
