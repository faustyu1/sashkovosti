declare namespace App {
  interface Locals {
    /** Читатель текущего запроса. null — аноним или бэкенд молчит. */
    me: import('./lib/api').Me | null;
  }
}
