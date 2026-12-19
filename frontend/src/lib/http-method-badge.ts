export type HttpMethodBadge = {
  label: string;
  fullLabel: string;
  color: string;
};

const swaggerMethods: Record<string, { label: string; color: string }> = {
  GET: { label: "GET", color: "#61affe" },
  POST: { label: "POST", color: "#49cc90" },
  PUT: { label: "PUT", color: "#fca130" },
  PATCH: { label: "PTCH", color: "#50e3c2" },
  DELETE: { label: "DEL", color: "#f93e3e" },
  HEAD: { label: "HEAD", color: "#9012fe" },
  OPTIONS: { label: "OPT", color: "#0d5aa7" },
};

export function httpMethodBadge(method: string): HttpMethodBadge {
  const fullLabel = method.trim().toUpperCase() || "HTTP";
  const preset = swaggerMethods[fullLabel];
  return {
    label: preset?.label ?? fullLabel.slice(0, 4),
    fullLabel,
    color: preset?.color ?? "#000000",
  };
}
