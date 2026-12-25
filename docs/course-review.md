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
