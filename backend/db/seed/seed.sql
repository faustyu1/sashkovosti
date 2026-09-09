-- Сгенерировано db/seed/generate.mjs из web/src/data/mock.ts.
-- Правки вносить в моки и перегенерировать, а не сюда.

begin;

truncate comments, articles, users, rubrics restart identity cascade;

insert into rubrics (slug, title, scope, position) values
    ('politika', 'Внутренняя политика', 'Расстановка сил в квартире, переговоры и односторонние решения', 0),
    ('ekonomika', 'Экономика', 'Цены у метро, курс доставки, состояние общего бюджета', 1),
    ('proisshestviya', 'Происшествия', 'Всё, что случилось внезапно и без предупреждения', 2),
    ('kultura', 'Культура', 'Плейлисты, сериалы и споры о них', 3),
    ('sport', 'Спорт', 'Абонемент, лестница, дворовые дисциплины', 4);

insert into users (telegram_id, username, display_name, is_editor) values
    (null, 'izdanie', 'Редакция', true),
    (1001, 'terentieva', 'Оля Терентьева', true),
    (1002, 'guryev', 'Миша Гурьев', true),
    (1003, 'dkovalev', 'Данил Ковалёв', true);

insert into articles
    (slug, title, lead, dateline, body, priority, rubric_id, author_id, status, published_at)
values
    ('danil-propustil-paru', 'Данил пропустил пару третий раз за неделю', 'Источники в общежитии сообщают о системном характере отсутствия. Официальных комментариев не поступало.', 'Москва',
     array['Данил Ковалёв не явился на пару по математическому анализу в понедельник — третий пропуск за текущую неделю. Об этом изданию сообщили два источника, знакомых с ситуацией в блоке 412.', 'По словам одного из них, будильник был поставлен на 07:10 и сработал. Дальнейшая последовательность событий восстанавливается по косвенным признакам: телефон обнаружен под кроватью, экран заблокирован, уведомление о будильнике отклонено вручную.', 'Второй источник указывает на предшествующие обстоятельства. В воскресенье вечером Ковалёв заявил соседям, что «сегодня ляжет рано». Свет в комнате был выключен в 03:20.', 'Преподаватель курса на запрос издания не ответил. В деканате ситуацию не комментируют.', 'Ковалёв на звонки не отвечал. В 14:30 он был замечен в столовой в хорошем расположении духа.'], 1,
     (select id from rubrics where slug = 'politika'),
     (select id from users where username = 'izdanie'),
     'published', now() - interval '3420 seconds'),
    ('shaurma-podorozhala', 'Шаурма у метро подорожала на 40% за квартал', 'Продавец связывает рост с логистикой. Постоянные покупатели говорят о сокращении порции.', 'Москва',
     array['Стоимость большой шаурмы в павильоне у южного выхода метро выросла с 250 до 350 рублей. Изменение произошло в три этапа с начала июня, при этом ценник переписывался маркером поверх предыдущего.', 'Продавец в разговоре с изданием объяснил повышение подорожанием лаваша и «всей логистики». Уточнить, что входит в логистику, он отказался.', 'Опрошенные покупатели независимо друг от друга отметили, что порция стала легче. Прямых измерений издание не проводило.', 'Соседний павильон удерживает цену на уровне 300 рублей, но работает с 12:00.'], 2,
     (select id from rubrics where slug = 'ekonomika'),
     (select id from users where username = 'terentieva'),
     'published', now() - interval '8940 seconds'),
    ('sosedi-sverlyat', 'Соседи сверху возобновили работы на четвёртый день', 'Переговоры через дверь результата не дали.', 'Москва',
     array['Шум дрели в квартире сверху зафиксирован в 09:03, что на 57 минут раньше законного начала работ по будням в жилых домах.', 'Попытка урегулировать вопрос была предпринята в 09:20. Дверь открыли, выслушали и закрыли. Работы возобновились через четыре минуты.', 'По оценке издания, сверление ведётся в несущей стене между кухней и коридором. Проект перепланировки соседи не показали.', 'Следующая попытка переговоров назначена на утро вторника.'], 2,
     (select id from rubrics where slug = 'proisshestviya'),
     (select id from users where username = 'izdanie'),
     'published', now() - interval '9960 seconds'),
    ('kot-vernulsya', 'Кот вернулся спустя сутки, комментариев не дал', 'Обстоятельства отсутствия остаются невыясненными.', 'Москва',
     array['Кот Борис, пропавший из виду в воскресенье около 18:00, обнаружен в понедельник вечером на подоконнике кухни. Он был сухой, чистый и сыт.', 'Осмотр квартиры показал, что все окна оставались закрытыми. Дверь на балкон заперта с зимы.', 'Версия о том, что кот всё время находился в шкафу с постельным бельём, проверялась дважды в течение суток и оба раза не подтвердилась.', 'На попытки выяснить обстоятельства Борис не отреагировал и ушёл спать.'], 2,
     (select id from rubrics where slug = 'proisshestviya'),
     (select id from users where username = 'dkovalev'),
     'published', now() - interval '10860 seconds'),
    ('moloko-konchilos', 'В холодильнике кончилось молоко', null, 'Москва',
     array['Пакет молока, приобретённый в субботу, опустошён. Дата обнаружения — понедельник, 18:02.', 'Согласно установленному в квартире порядку, обнаруживший пустую упаковку обязан её выбросить. Упаковка возвращена в холодильник.', 'Ответственность за расход никто на себя не взял.'], 3,
     (select id from rubrics where slug = 'ekonomika'),
     (select id from users where username = 'izdanie'),
     'published', now() - interval '16740 seconds'),
    ('abonement-prostaivaet', 'Абонемент в зал не использовался 26 дней', null, 'Москва',
     array['С момента последнего посещения зала прошло 26 дней. Абонемент действует до февраля и продлению не подлежит.', 'Стоимость одного фактического посещения с начала года составляет 1 340 рублей.', 'Владелец абонемента заявил, что «со следующей недели точно». Аналогичное заявление зафиксировано изданием 12 августа.'], 3,
     (select id from rubrics where slug = 'sport'),
     (select id from users where username = 'terentieva'),
     'published', now() - interval '19560 seconds'),
    ('pereehal-shkaf', 'Шкаф в коридоре передвинут без согласования', null, 'Москва',
     array['Шкаф, стоявший у входной двери с момента заселения, перемещён к противоположной стене. Решение принято единолично и в отсутствие остальных жильцов.', 'Инициатор перестановки объясняет её тем, что «так проходимее». Дверь в ванную теперь открывается на 40 градусов вместо 90.', 'Вопрос вынесен на обсуждение в общий чат. За возврат высказались двое, против — один, ещё один поставил реакцию с огнём.'], 3,
     (select id from rubrics where slug = 'politika'),
     (select id from users where username = 'guryev'),
     'published', now() - interval '22260 seconds'),
    ('seriya-bez-obsuzhdeniya', 'Серия просмотрена в одиночку в нарушение договорённости', null, 'Москва',
     array['Пятая серия сезона, который договорились смотреть вместе, просмотрена одним из участников самостоятельно в ночь на понедельник.', 'Факт установлен по позиции ползунка в приложении. Попытка отмотать его назад была предпринята, но история просмотра сохраняется на сервере.', 'Сторона, нарушившая договорённость, предложила пересмотреть серию и делать вид. Предложение отклонено.'], 3,
     (select id from rubrics where slug = 'kultura'),
     (select id from users where username = 'terentieva'),
     'published', now() - interval '27360 seconds'),
    ('dostavka-opozdala', 'Доставка опоздала на 50 минут, курьер сослался на лифт', null, 'Москва',
     array['Заказ, оформленный в 12:40 с расчётным временем 25 минут, доставлен в 14:15.', 'Курьер объяснил задержку неработающим лифтом. Лифт в подъезде работает.', 'Компенсация в виде промокода на 15% начислена автоматически и действует до конца дня.'], 3,
     (select id from rubrics where slug = 'ekonomika'),
     (select id from users where username = 'izdanie'),
     'published', now() - interval '30060 seconds'),
    ('chajnik-vykipel', 'Чайник выкипел второй раз за месяц', null, 'Москва',
     array['Электрический чайник со сломанным автоотключением доведён до полного выкипания. Пострадавших нет, запах держался около часа.', 'Чайник признан неисправным ещё в августе. Решение о покупке нового принято, но не исполнено.', 'До замены на кухне действует правило: включил — стой рядом.'], 3,
     (select id from rubrics where slug = 'proisshestviya'),
     (select id from users where username = 'guryev'),
     'published', now() - interval '34260 seconds'),
    ('noski-ne-nashlis', 'Второй носок из пары не обнаружен', null, 'Москва',
     array['После стирки в барабане обнаружен один носок из пары. Второй не найден ни в машине, ни в корзине, ни за ней.', 'Пара признана утраченной. Оставшийся носок помещён в ящик к четырём другим одиночным носкам.'], 4,
     (select id from rubrics where slug = 'proisshestviya'),
     (select id from users where username = 'dkovalev'),
     'published', now() - interval '38160 seconds'),
    ('zaryadka-propala', 'Зарядка от ноутбука не найдена третий день', null, 'Москва',
     array['Блок питания, в последний раз использовавшийся в пятницу на кухне, не обнаружен.', 'Заряда ноутбука хватает на 40 минут. Работа перенесена в комнату с ближайшей розеткой и чужой зарядкой.'], 4,
     (select id from rubrics where slug = 'proisshestviya'),
     (select id from users where username = 'guryev'),
     'published', now() - interval '40260 seconds'),
    ('lestnica-vmesto-lifta', 'Подъём на девятый этаж занял 4 минуты 20 секунд', null, 'Москва',
     array['При неработающем лифте зафиксирован подъём на девятый этаж за 4 минуты 20 секунд с пакетом продуктов в каждой руке.', 'Предыдущий результат — 5 минут 05 секунд, август, без пакетов.'], 4,
     (select id from rubrics where slug = 'sport'),
     (select id from users where username = 'dkovalev'),
     'published', now() - interval '42660 seconds'),
    ('pleylist-perepisan', 'Совместный плейлист изменён без объявления', null, 'Москва',
     array['Из совместного плейлиста удалены семь треков, добавлены двенадцать. Автор изменений не указан, но история правок доступна всем участникам.', 'Один из удалённых треков возвращён обратно через 20 минут.'], 4,
     (select id from rubrics where slug = 'kultura'),
     (select id from users where username = 'terentieva'),
     'published', now() - interval '45540 seconds'),
    ('schet-za-svet', 'Счёт за электричество вырос на 600 рублей', null, 'Москва',
     array['Начисление за август составило 3 210 рублей против 2 610 в июле.', 'Рост связывают с обогревателем, который включали в конце августа. Обогреватель за это время использовался четыре ночи.'], 4,
     (select id from rubrics where slug = 'ekonomika'),
     (select id from users where username = 'izdanie'),
     'published', now() - interval '48360 seconds'),
    ('obshchij-chat-pereimenovan', 'Общий чат переименован в четвёртый раз за месяц', null, 'Москва',
     array['Название общего чата изменено в 02:14. Предыдущие три переименования также приходились на ночное время.', 'Возврат прежнего названия обсуждается. Кто именно переименовал, известно всем.'], 4,
     (select id from rubrics where slug = 'politika'),
     (select id from users where username = 'guryev'),
     'published', now() - interval '50460 seconds'),
    ('budilnik-perenesen', 'Будильник перенесён на 20 минут вперёд шесть раз подряд', null, 'Москва',
     array['Суммарный перенос составил два часа. Первый сигнал прозвучал в 06:00, подъём состоялся в 08:00.', 'Функция отложенного сигнала на телефоне отключалась дважды и оба раза включалась обратно.'], 4,
     (select id from rubrics where slug = 'politika'),
     (select id from users where username = 'terentieva'),
     'published', now() - interval '53160 seconds'),
    ('zont-ostavlen-v-kafe', 'Зонт оставлен в кафе и возвращён владельцу', null, 'Москва',
     array['Зонт, забытый в кафе на Покровке в субботу, сохранён персоналом и выдан владельцу в воскресенье по описанию.', 'Это первый случай возврата зонта в истории издания.'], 4,
     (select id from rubrics where slug = 'proisshestviya'),
     (select id from users where username = 'izdanie'),
     'published', now() - interval '88260 seconds');

create temporary table seed_comment_ids (mock_id text primary key, id bigint not null) on commit drop;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'danil-propustil-paru'),
            null,
            (select id from users where username = 'terentieva'),
            0, 'Я его видела в 11 утра, он шёл за кофе. Никуда он не спешил.', now() - interval '2940 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c1', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'danil-propustil-paru'),
            (select id from seed_comment_ids where mock_id = 'c1'),
            (select id from users where username = 'guryev'),
            1, 'Это ничего не доказывает. За кофе можно идти и после пары.', now() - interval '2580 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c1r1', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'danil-propustil-paru'),
            (select id from seed_comment_ids where mock_id = 'c1'),
            (select id from users where username = 'terentieva'),
            1, 'Пара заканчивается в 10:35.', now() - interval '2400 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c1r2', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'danil-propustil-paru'),
            null,
            (select id from users where username = 'dkovalev'),
            0, 'Требую опровержения. Я был на паре, просто сел сзади.', now() - interval '1620 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c2', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'danil-propustil-paru'),
            (select id from seed_comment_ids where mock_id = 'c2'),
            (select id from users where username = 'izdanie'),
            1, 'Редакция запросила список присутствовавших. Ответ будет опубликован.', now() - interval '1320 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c2r1', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'danil-propustil-paru'),
            null,
            (select id from users where username = 'guryev'),
            0, 'Третий раз за неделю это уже не пропуск, а расписание.', now() - interval '60 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c3', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'shaurma-podorozhala'),
            null,
            (select id from users where username = 'guryev'),
            0, 'В том, что с 12, и есть весь смысл. Утром выбора нет.', now() - interval '7860 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c4', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'shaurma-podorozhala'),
            null,
            (select id from users where username = 'dkovalev'),
            0, 'Взвесил. 380 грамм. В июне было 460.', now() - interval '7020 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c5', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'shaurma-podorozhala'),
            (select id from seed_comment_ids where mock_id = 'c5'),
            (select id from users where username = 'terentieva'),
            1, 'Откуда данные за июнь?', now() - interval '6840 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c5r1', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'shaurma-podorozhala'),
            (select id from seed_comment_ids where mock_id = 'c5'),
            (select id from users where username = 'dkovalev'),
            1, 'Я взвешиваю с июня.', now() - interval '6780 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c5r2', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'sosedi-sverlyat'),
            null,
            (select id from users where username = 'terentieva'),
            0, 'У них ремонт с марта. Это уже не ремонт, это образ жизни.', now() - interval '9360 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c6', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'kot-vernulsya'),
            null,
            (select id from users where username = 'guryev'),
            0, 'Проверяли за стиральной машиной? Там полость.', now() - interval '10260 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c7', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'kot-vernulsya'),
            (select id from seed_comment_ids where mock_id = 'c7'),
            (select id from users where username = 'dkovalev'),
            1, 'Проверяли. Там его миска, которую он туда утащил в июле.', now() - interval '9960 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c7r1', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'kot-vernulsya'),
            null,
            (select id from users where username = 'terentieva'),
            0, 'Он сытый. Значит его кто-то кормил. Значит он выходил.', now() - interval '9000 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c8', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'moloko-konchilos'),
            null,
            (select id from users where username = 'dkovalev'),
            0, 'Я не пью молоко.', now() - interval '15660 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c9', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'moloko-konchilos'),
            null,
            (select id from users where username = 'guryev'),
            0, 'Я тоже не пью молоко.', now() - interval '15540 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c10', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'moloko-konchilos'),
            null,
            (select id from users where username = 'terentieva'),
            0, 'Кто-то в этой квартире пьёт молоко.', now() - interval '15000 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c11', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'abonement-prostaivaet'),
            null,
            (select id from users where username = 'guryev'),
            0, 'Считать стоимость посещения — это способ сделать себе больно, а не мотивация.', now() - interval '18060 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c12', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'pereehal-shkaf'),
            null,
            (select id from users where username = 'dkovalev'),
            0, 'Огонь означал, что мне всё равно.', now() - interval '20940 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c13', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'seriya-bez-obsuzhdeniya'),
            null,
            (select id from users where username = 'dkovalev'),
            0, 'Пересмотреть и делать вид — это рабочая схема, между прочим.', now() - interval '26460 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c14', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'seriya-bez-obsuzhdeniya'),
            (select id from seed_comment_ids where mock_id = 'c14'),
            (select id from users where username = 'terentieva'),
            1, 'Ты выдаёшь себя реакцией на повороты. Она у тебя запаздывает.', now() - interval '26100 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c14r1', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'chajnik-vykipel'),
            null,
            (select id from users where username = 'terentieva'),
            0, 'Правило «стой рядом» работает ровно до первого уведомления в телефоне.', now() - interval '33060 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c15', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'zaryadka-propala'),
            null,
            (select id from users where username = 'terentieva'),
            0, 'Она у меня. Взяла в пятницу и забыла сказать.', now() - interval '39420 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c16', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'pleylist-perepisan'),
            null,
            (select id from users where username = 'guryev'),
            0, 'Который вернули — мой. Спасибо.', now() - interval '43860 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c17', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'obshchij-chat-pereimenovan'),
            null,
            (select id from users where username = 'dkovalev'),
            0, 'Название хорошее. Оставляем.', now() - interval '49560 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c18', id from inserted;

with inserted as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'zont-ostavlen-v-kafe'),
            null,
            (select id from users where username = 'guryev'),
            0, 'Ставьте в новость плашку «хорошие новости», это редкость.', now() - interval '87360 seconds')
    returning id
)
insert into seed_comment_ids (mock_id, id) select 'c19', id from inserted;

commit;
