# Домашнее задание 2 (GitOps): приватный репозиторий и чужой чарт со своими values

## Ситуация

В работе манифесты почти никогда не лежат в публичном репозитории, а половину того, что стоит в
кластере, написали не вы: это чужие Helm-чарты, к которым команда добавляет свои настройки. На
занятии преподаватель показал оба случая: подключил к Argo CD приватный репозиторий и поставил
чарт podinfo с values из отдельного репозитория. Теперь вы делаете то же самое в своих
репозиториях. Один раз руками — чтобы запомнилось.

## Что понадобится

- minikube с Argo CD с занятия: namespace `argo-cd`, интерфейс — http://localhost:8080 через
  port-forward (команды — в [README](README.md) рядом).
- Аккаунт на GitHub, `git` и `kubectl`.
- Манифесты `hellogo` из [ДЗ 1](HOMEWORK.md) или из каталога [`gitops/hellogo-app`](hellogo-app)
  этого репозитория.
- Для справки — файл с занятия [`podinfo-app.yaml`](podinfo-app.yaml). В нём адрес приватного
  репозитория преподавателя: у вас он не откроется, подставьте свой.

После каждого шага есть **проверка**. Не переходите дальше, пока она не проходит.

## Базовое задание

### Часть 1. Приватный репозиторий

1. **Создайте приватный репозиторий.** На GitHub — новый репозиторий с видимостью **Private**,
   например `gitops-private`. Положите в него каталог `hellogo-app/` с тремя манифестами
   (`deployment.yaml`, `service.yaml`, `secret.yaml`), закоммитьте и запушьте.

   **Проверка:** откройте адрес репозитория в окне инкогнито — GitHub отвечает 404.

2. **Попробуйте создать приложение, не подключая репозиторий.** В Argo CD — **+ NEW APP**:
   **Application Name** `hellogo-private`, **Project Name** `default`, **Sync Policy** `Automatic`
   (с **Prune Resources** и **Self Heal**), **Auto-Create Namespace**, **Repository URL** — адрес
   приватного репозитория, **Path** `hellogo-app`, **Cluster URL** `https://kubernetes.default.svc`,
   **Namespace** `hellogo-private`.

   **Проверка:** приложение не создаётся, Argo CD показывает ошибку. Сохраните её текст — он
   понадобится в ответах.

3. **Создайте токен только для этого репозитория.** GitHub → **Settings** → **Developer settings**
   → **Personal access tokens** → **Fine-grained tokens** → **Generate new token**:
   - **Expiration** — 7 дней;
   - **Repository access** — **Only select repositories** и ваш приватный репозиторий;
   - **Permissions** → **Repository permissions** → **Contents** — **Read-only**.

   Скопируйте токен: GitHub покажет его один раз.

   > Токен — это пароль. Не коммитьте его, не отправляйте в чат и следите, чтобы он не попал на
   > скриншоты.

4. **Подключите репозиторий к Argo CD.** **Settings** → **Repositories** → **+ CONNECT REPO**,
   подключение по **HTTPS**: тип `git`, проект `default`, **Repository URL** — адрес приватного
   репозитория, **Username** — ваш логин на GitHub, **Password** — токен. Нажмите **CONNECT**.

   **Проверка:** репозиторий появился в списке со статусом **Successful**.

5. **Создайте приложение ещё раз** — с теми же полями, что на шаге 2.

   **Проверка:** плитка `hellogo-private` — **Synced** и **Healthy**. Страница открывается:

   ```bash
   kubectl -n hellogo-private port-forward service/hello-service 8082:80
   ```

   http://localhost:8082 показывает приветствие.

6. **Измените приложение через git.** Поменяйте число реплик в `deployment.yaml` приватного
   репозитория, закоммитьте и запушьте.

   **Проверка:** после **REFRESH** (или через две-три минуты) в приложении новый коммит, число
   подов изменилось. Argo CD читает приватный репозиторий так же, как публичный.

### Часть 2. Чужой чарт, свои values

Чарт podinfo лежит в публичном Helm-репозитории его автора. Ваши настройки для него — в вашем
приватном репозитории. Приложение в Argo CD собирается из двух источников.

7. **Положите values в приватный репозиторий.** Файл `podinfo/podinfo-values.yaml`:

   ```yaml
   replicaCount: 2
   ui:
     message: "Привет от <ваше имя>"
     color: "#2e7d32"
   ```

   Закоммитьте и запушьте.

8. **Опишите приложение файлом.** В том же репозитории создайте `argocd/podinfo.yaml`. Каталог
   `argocd/` не входит в `Path` ни одного приложения, поэтому сам Argo CD его не применяет.

   ```yaml
   apiVersion: argoproj.io/v1alpha1
   kind: Application
   metadata:
     name: podinfo
     namespace: argo-cd
   spec:
     project: default
     sources:                                    # два источника вместо одного source
       - repoURL: https://stefanprodan.github.io/podinfo   # чарт: чужой Helm-репозиторий
         chart: podinfo
         targetRevision: 6.17.0                  # версия чарта
         helm:
           valueFiles:
             - $values/podinfo/podinfo-values.yaml   # путь от корня вашего репозитория
       - repoURL: https://github.com/<вы>/<приватный репозиторий>.git   # values: ваш репозиторий
         targetRevision: HEAD
         ref: values                             # на это имя ссылается $values
     destination:
       server: https://kubernetes.default.svc
       namespace: podinfo
     syncPolicy:
       automated:
         prune: true
         selfHeal: true
       syncOptions:
         - CreateNamespace=true
   ```

   Закоммитьте, запушьте и примените:

   ```bash
   kubectl apply -f argocd/podinfo.yaml
   ```

   > Если с занятия осталось приложение `podinfo`, сначала удалите его в интерфейсе (**DELETE**)
   > и дождитесь, пока плитка исчезнет. Иначе `kubectl apply` изменит старое приложение, а не
   > создаст новое.

   **Проверка:** плитка `podinfo` — **Synced** и **Healthy**, в дереве два пода. Страница:

   ```bash
   kubectl -n podinfo port-forward service/podinfo 9898:9898
   ```

   http://localhost:9898 показывает ваше сообщение на зелёном фоне.

9. **Поменяйте настройку через git.** Измените `message` в `podinfo/podinfo-values.yaml`,
   закоммитьте и запушьте.

   **Проверка:** после **REFRESH** приложение обновилось. Поды пересозданы, поэтому перезапустите
   port-forward — на странице новый текст. Чарт вы не трогали: изменился только ваш файл.

10. **Посмотрите, что думает об этом Helm.**

    ```bash
    helm list -A
    ```

    **Проверка:** релиза `podinfo` в списке нет, хотя чарт установлен и работает.

## Продвинутое задание (по желанию)

11. **Сломайте путь к values.** В `argocd/podinfo.yaml` уберите каталог из пути —
    `$values/podinfo-values.yaml` — и примените файл.

    **Проверка:** приложение показывает ошибку; в её тексте виден путь, по которому Argo CD искал
    файл. Верните правильный путь и примените файл ещё раз — ошибка исчезла.

12. **Вторая среда из того же чарта.** Добавьте `podinfo/podinfo-values-prod.yaml` (три реплики,
    другой цвет и текст) и второе приложение `podinfo-prod` в namespace `podinfo-prod`: файл
    `argocd/podinfo-prod.yaml` — копия первого с другим именем, namespace и файлом values.

    **Проверка:** в интерфейсе два приложения из одного чарта одной версии. Они отличаются только
    файлом values; страницы на разных портах показывают разный цвет и текст:

    ```bash
    kubectl -n podinfo-prod port-forward service/podinfo-prod 9899:9898
    ```

## Что сдать

Ссылку на приватный репозиторий присылать не нужно — преподаватель его не увидит.

1. Скриншоты: список репозиториев в **Settings → Repositories** со статусом **Successful**;
   приложения `hellogo-private` и `podinfo` (Synced, Healthy); страница podinfo с вашим
   сообщением. Токена на скриншотах быть не должно.
2. Текст файла `argocd/podinfo.yaml`.
3. Короткие ответы:
   - Какую ошибку показал Argo CD на шаге 2? Можно ли по ней понять, что репозиторий приватный,
     а не отсутствует вовсе?
   - Какие права вы дали токену и почему не больше?
   - Зачем приложению `podinfo` два источника? Что означает `$values` и от чего считается путь
     после него?
   - Почему `helm list -A` не показывает podinfo?
   - Что произойдёт с приложениями, когда срок токена закончится? Как вы об этом узнаете?

## Уборка

Стенд локальный, удалять не обязательно. Начисто: удалите приложения в интерфейсе (**DELETE**),
затем

```bash
kubectl delete namespace hellogo-private podinfo podinfo-prod --ignore-not-found
```

Отключите репозиторий в **Settings → Repositories** и удалите токен на GitHub — даже если его
срок ещё не вышел.

**Документация:** [Private repositories](https://argo-cd.readthedocs.io/en/stable/user-guide/private-repositories/) ·
[Multiple sources](https://argo-cd.readthedocs.io/en/stable/user-guide/multiple_sources/) ·
[Helm as a source](https://argo-cd.readthedocs.io/en/stable/user-guide/helm/) ·
[GitHub: fine-grained personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)
