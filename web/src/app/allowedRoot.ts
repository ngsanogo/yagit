import { api } from '../api/client';

/**
 * The allowed root, without walking the disk.
 *
 * Shared by every screen that only needs the place open, clone and init may
 * land: the Scan in box before the first discover answers, the onboarding
 * sentence, and the clone/init placeholders. Discovering repositories still
 * reports the same string, but those screens must not wait on a home-directory
 * walk for a value the daemon already holds.
 */
export const allowedRootQuery = {
  queryKey: ['prefs', 'root'],
  queryFn: api.allowedRoot,
} as const;
