import { createClient, type SupabaseClient } from "@supabase/supabase-js";

/**
 * Cria cliente Supabase exclusivamente para autenticação em memória (P1).
 * persistSession: false e detectSessionInUrl: false garantem zero escrita em localStorage/cookies.
 */
export function createSupabaseAuthClient(
  supabaseUrl: string,
  supabaseAnonKey: string,
): SupabaseClient {
  return createClient(supabaseUrl, supabaseAnonKey, {
    auth: {
      persistSession: false,
      autoRefreshToken: true,
      detectSessionInUrl: false,
    },
  });
}
