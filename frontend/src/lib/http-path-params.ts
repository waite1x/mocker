export type PathParameter = {
  key: string;
  value: string;
  enabled?: boolean;
};

type UrlParts = {
  prefix: string;
  path: string;
  suffix: string;
};

function splitUrlForPath(url: string): UrlParts {
  const suffixAt = url.search(/[?#]/);
  const address = suffixAt < 0 ? url : url.slice(0, suffixAt);
  const suffix = suffixAt < 0 ? "" : url.slice(suffixAt);
  const schemeAt = address.indexOf("://");
  let pathStart = 0;
  if (schemeAt >= 0) {
    const pathAt = address.indexOf("/", schemeAt + 3);
    pathStart = pathAt < 0 ? address.length : pathAt;
  } else if (address.startsWith("//")) {
    const pathAt = address.indexOf("/", 2);
    pathStart = pathAt < 0 ? address.length : pathAt;
  } else if (address.startsWith("{{")) {
    let offset = 0;
    while (address.startsWith("{{", offset)) {
      const end = address.indexOf("}}", offset + 2);
      if (end < 0) break;
      offset = end + 2;
    }
    if (address.startsWith("/", offset)) pathStart = offset;
  }
  return {
    prefix: address.slice(0, pathStart),
    path: address.slice(pathStart),
    suffix,
  };
}

export function extractPathParameterNames(url: string) {
  const { path } = splitUrlForPath(url);
  const names: string[] = [];
  for (const match of path.matchAll(/(?<!\{)\{([^{}]+)\}(?!\})/g)) {
    const name = match[1].trim();
    if (name && !names.includes(name)) names.push(name);
  }
  return names;
}

export function resolvePathParameters(
  url: string,
  parameters: PathParameter[],
  expand: (value: string) => string,
) {
  const { prefix, path, suffix } = splitUrlForPath(url);
  const resolvedPath = path.replace(/(?<!\{)\{([^{}]+)\}(?!\})/g, (match, rawName: string) => {
    const name = rawName.trim();
    const parameter = parameters.find((item) => item.key.trim() === name);
    if (!parameter || parameter.enabled === false) return match;
    const value = expand(parameter.value);
    if (value === "") return match;
    return encodeURIComponent(value);
  });
  return `${prefix}${resolvedPath}${suffix}`;
}
