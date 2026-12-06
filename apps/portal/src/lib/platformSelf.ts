import { profile } from './api'
import { platformAdmins } from './platform'

/**
 * The signed-in account's id if it administers the platform, and null if not.
 *
 * Asked of the server rather than read from the session: the platform routes
 * answer 404 to anybody else, so a successful read of them is the answer.
 */
export async function platformSelf(): Promise<string | null> {
  try {
    const me = await profile()
    await platformAdmins()
    return me.id
  } catch {
    return null
  }
}
