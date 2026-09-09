import { defineMiddleware } from 'astro:middleware';
import { getMe } from './lib/api';

// Кто читает — выясняется один раз за запрос и лежит в locals: шапке это
// нужно для кнопки выхода, статье — чтобы решить, показывать форму ответа
// или предложение войти.
export const onRequest = defineMiddleware(async (context, next) => {
  const me = await getMe(context.request.headers.get('cookie'));
  context.locals.me = me;

  const response = await next();

  // Страница вошедшего содержит его имя и его права. Класть такое в общий
  // кеш нельзя ни при каких условиях — иначе следующий читатель получит
  // страницу с чужим именем. Решение принимается здесь, а не на каждой
  // странице по отдельности: забыть в одном месте слишком легко.
  if (me) {
    response.headers.set('Cache-Control', 'private, no-store');
    response.headers.set('Vary', 'Cookie');
  }

  return response;
});
