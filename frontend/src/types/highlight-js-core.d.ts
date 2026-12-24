declare module "highlight.js/lib/core" {
  import type { HLJSApi } from "highlight.js";
  const highlighter: HLJSApi;
  export default highlighter;
}
