/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_BASE_URL: string
  readonly VITE_SUPABASE_URL: string
  readonly VITE_SUPABASE_ANON_KEY: string
  readonly VITE_ENABLE_TEST_AUTH?: string
  readonly VITE_TEST_AUTH_TOKEN_A?: string
  readonly VITE_TEST_AUTH_TOKEN_B?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
