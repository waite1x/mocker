/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_BASE_PATH?: string;
  readonly VITE_MOCK_API_PREFIX?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
