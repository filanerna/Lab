# Отчёт по заданию 1. Внутренняя SEO

ФИО: Митенкова Елизавета, Митенкова Екатерина  Группа: ИС-123/9  Дата: 14.12.2026

## Часть A. Найденные ошибки

| № чек-листа | Файл | Что было не так | Что исправил |
|---|---|---|---|
| 1 | index.html | Не указан язык документа | Добавили lang="ru" в тег html |
| 2 | index.html, menu.html | Не добавлен мета-тег viewport | Добавили мета-тег в head |
| 3 | index.html, menu.html | Не информативный тег title | Исправили тег title |
| 4 | index.html, menu.html | У двух страниц одинаковый title | Исправили на разные title |
| 5 | index.html, menu.html | Нет мета-описания | Добавили мета-описание в head |
| 6 | index.html | Несколько или нет тегов h1, теги расположены не по порядку | Исправили иерархию тегов |
| 7 | menu.html | Теги представлены в виде div | Заменили div в заголовках на h1-h6 |
| 8 | index.html | Нет описания картинок | Добавили описание в теге alt |
| 9 | menu.html | Страница закрыта от индексации | Убрали noindex в robots |
| 10 | index.html, menu.html | Неинформативные ссылки | Исправили текст в тегах <a> |
| 11 | index.html, menu.html | Ссылка "Контакты" ведёт на несуществующую страницу | Удалили ссылку "Контакты" из навигации |
| 12 | index.html, menu.html | Нет <link rel="canonical"> | Добавили каноничную ссылку в head |

## Часть Б. Файлы для робота
- `robots.txt` создан: да
- `sitemap.xml` создан и открывается в браузере: да
- Open Graph добавлен: да

## Часть В. Lighthouse (один и тот же компьютер)

| Категория index.html | До | После |
|---|---|---|
| SEO | 82 | 100 |
| Accessibility | 71 | 100 |

| Категория menu.html | До | После |
|---|---|---|
| SEO | 50 | 100 |
| Accessibility | 100 | 100 |

Names and labels
Image elements do not have [alt] attributes

Internationalization and localization
<html> element does not have a [lang] attribute

Navigation
Heading elements are not in a sequentially-descending order

Content Best Practices
Document does not have a meta description
Image elements do not have [alt] attributes


### Вывод (3–5 предложений):
Исправили все недочёты, в результате чего Accessibility и SEO улучшились до 100. Исправили найденные Lighthouse замечания:
  - Добавили alt к изображениям
  - Указали язык документа lang="ru"
  - Исправили иерархию тегов заголовков
  - Добавили мета-описание
  - Исправили неиндексирование страницы
Исправили то, что Lighthouse не смог заметить:
  - Добавили мета-тег viewport в head
  - Исправили тег title на информативный и добавили разные title разным страницам
  - Сделали ссылки информативными
  - Удалили несуществующие ссылки
  - Добавили <link rel="canonical"> в head

&nbsp;

## Что осталось неисправленным и почему

Убрали страницу Контакты с обеих страниц, из-за чего внешний вид сайта частично изменился.
