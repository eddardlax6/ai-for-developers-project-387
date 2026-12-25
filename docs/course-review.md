# Проверка календаря и автоматизации

Второй проект находится в [репозитории 387](https://github.com/eddardlax6/ai-for-developers-project-387). [Рабочая версия с темой встречи](https://xec-calendar-387.onrender.com) хранит данные в памяти. Для демонстрации используйте вымышленные сведения.

| Что проверить | Подтверждение |
| --- | --- |
| Запуск и тесты основной ветки на 0462876 | [CI](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51801947358), [Hexlet](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51801947430). Тесты Хекслета отложены до ревью |
| Работа с обращением | [Разбор](https://github.com/eddardlax6/ai-for-developers-project-387/issues/1), [спецификация](https://github.com/eddardlax6/ai-for-developers-project-387/issues/5), [тикет](https://github.com/eddardlax6/ai-for-developers-project-387/issues/6), [согласование](https://github.com/eddardlax6/ai-for-developers-project-387/issues/1#issuecomment-8067770991) |
| Реализация, риск, откат, контрольные поломки и ответы на замечания | [PR №7](https://github.com/eddardlax6/ai-for-developers-project-387/pull/7), [общий комментарий](https://github.com/eddardlax6/ai-for-developers-project-387/pull/7#issuecomment-8068456815), [строка diff](https://github.com/eddardlax6/ai-for-developers-project-387/pull/7#discussion_r5055485654) |
| Проверенная версия 5e724a1 | [11 сценариев Playwright и SHA](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51798857104), [ревью](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51798857123), [решение о слиянии](https://github.com/eddardlax6/ai-for-developers-project-387/pull/7#issuecomment-8069060663) |
| Лимит трёх попыток | [Четвёртый запуск пропустил установку и модель](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51799105703), [ответ с SHA](https://github.com/eddardlax6/ai-for-developers-project-387/pull/7#issuecomment-8068625683) |
| Выпуск версии | [Release PR №8](https://github.com/eddardlax6/ai-for-developers-project-387/pull/8) |
| Ежедневный аудит | [Первый учебный запуск](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51786722078), [повтор](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51787228974), [находка](https://github.com/eddardlax6/ai-for-developers-project-387/issues/3), [журнал](https://github.com/eddardlax6/ai-for-developers-project-387/issues/4) |

## Границы демонстрации

В PR №7 [подготовка спецификации](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51788747976) и [реализация](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51794136453) в Actions завершились ошибкой provider.transport. Локальный агент подготовил документы, реализацию и исправления. Три интерактивных запуска в PR отменены. Подробности и результаты контрольных проверок сохранены в описании PR.

Для отдельной проверки работы агента в Actions открыто [обращение о счётчике символов](https://github.com/eddardlax6/ai-for-developers-project-387/issues/9).

## Самооценка

Самым сложным для меня оказалось сформулировать точный запрос к GitHub-агенту. Например, просьба «покажи остаток символов» оставляет открытым вопрос, что произойдёт при вводе 201-го символа. Поэтому в задаче про счётчик я отдельно указал лимит в 200 символов и поведение при превышении. Гость должен видеть, на сколько символов превышен лимит, и иметь возможность исправить текст целиком.

## Счётчик символов

В [обращении №9](https://github.com/eddardlax6/ai-for-developers-project-387/issues/9) агент [разобрал задачу](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51837122376) и [ответил в обсуждении](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51837235245). После сверки с формой [уточнили](https://github.com/eddardlax6/ai-for-developers-project-387/issues/9#issuecomment-8075122097), что проверка длины при отправке уже работает.

- [to-spec](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51839823534) опубликовал [спецификацию №11](https://github.com/eddardlax6/ai-for-developers-project-387/issues/11). Перед разбивкой уточнили поведение при пустой теме и при отказе на клиенте.
- [to-tickets](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51842817135) создал связанный [тикет №12](https://github.com/eddardlax6/ai-for-developers-project-387/issues/12). [Согласование](https://github.com/eddardlax6/ai-for-developers-project-387/issues/9#issuecomment-8076406868) опубликовано до запуска реализации.
- [implement-spec в Actions](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51847871322) завершился по таймауту. В журнале несколько ответов HTTP 500 через пять минут ожидания. Реализацию и [PR №13](https://github.com/eddardlax6/ai-for-developers-project-387/pull/13) подготовил локальный агент.
- С новым тестом на исходной форме [CI зафиксировал отсутствие счётчика](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51851757546). После реализации [проверки прошли](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51852063159). В PR есть [общее замечание](https://github.com/eddardlax6/ai-for-developers-project-387/pull/13#issuecomment-8077085676), [замечание к строке](https://github.com/eddardlax6/ai-for-developers-project-387/pull/13#discussion_r5057271980) и [независимое ревью](https://github.com/eddardlax6/ai-for-developers-project-387/pull/13#issuecomment-8077230525).
- Обе команды правки дошли до агента, но [общий запрос](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51852155567) закончился по таймауту, а [построчный](https://github.com/eddardlax6/ai-for-developers-project-387/actions/runs/51852190214) вернул agent_failed. Локальный агент добавил проверки ввода и вставки в 10de39c и исправил преждевременный сброс ошибки в cc6200d.
