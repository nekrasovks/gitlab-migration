package main
import (
 "bytes"           // Для работы с байтовыми буферами
 "encoding/json"   // Для работы с JSON данными
 "fmt"             // Для форматированного ввода-вывода
 "log"             // Для логирования ошибок
 "net/http"        // Для HTTP запросов
 "os"              // Для работы с операционной системой (файлы, аргументы)
 "os/exec"         // Для выполнения внешних команд
 "strconv"         // Для преобразования строк в числа
)

// Config структура для хранения конфигурации миграции
type Config struct {
 Token                 string   // Персональный токен GitLab API
 GitServerFrom         string   // URL исходного Git сервера (GitHub)
 GitServerTo           string   // URL целевого Git сервера (GitLab)
 OrganizationsGitHub   []string // Список организаций GitHub
 ReposGitHub           []string // Список репозиториев GitHub для миграции
 GroupsGitLab          []string // Список групп GitLab (целевые)
 ReposGitLab           []string // Список новых имен репозиториев в GitLab
 NamespaceGroupsGitLab []int    // Список namespace_id групп GitLab
 Depth                 int      // Глубина клонирования (0 - полная история)
}

// GitLabProject структура для создания проекта в GitLab через API
type GitLabProject struct {
 Name        string json:"name"         // Имя проекта в GitLab
 NamespaceID int    json:"namespace_id" // ID namespace группы в GitLab
}

func main() {
 // Конфигурация (аналог переменных из bash скрипта)
 config := Config{
  Token:                 "RanDoMTocken",
  GitServerFrom:         "git@github.company-name.fr:",
  GitServerTo:           "git@gitlab.company-name.fr:",
  OrganizationsGitHub:   []string{"orga-1-in-github", "orga-2-in-github", "orga-3-in-github"},
  ReposGitHub:           []string{"repo-1-in-orga-1-in-github", "repo-2-in-orga-2-in-github", "repo-3-in-orga-3-in-github"},
  GroupsGitLab:          []string{"destination-group-1-in-gitlab", "destination-group-2-in-gitlab", "destination-group-3-in-gitlab"},
  ReposGitLab:           []string{"new-repo-1-in-group-1-in-gitlab", "new-repo-2-in-group-1-in-gitlab", "new-repo-3-in-group-1-in-gitlab"},
  NamespaceGroupsGitLab: []int{251, 246, 246},
  Depth:                 100, // Клонировать только последние 100 коммитов
 }

 // Проверка глубины из аргументов командной строки
 if len(os.Args) > 1 {
  if depth, err := strconv.Atoi(os.Args[1]); err == nil && depth > 0 {
   config.Depth = depth
   fmt.Printf("Установлена глубина клонирования: %d коммитов\n", config.Depth)
  }
 }

 // Проверка длины массивов
 if !validateConfig(config) {
  log.Fatal("Ошибка: массивы конфигурации имеют разную длину")
 }

 // Миграция репозиториев
 if err := migrateRepositories(config); err != nil {
  log.Fatalf("Ошибка миграции: %v", err)
 }

 fmt.Println("Миграция завершена успешно!")
}

// validateConfig проверяет корректность конфигурации
func validateConfig(config Config) bool {
 length := len(config.ReposGitHub)

 if len(config.OrganizationsGitHub) != length ||
  len(config.GroupsGitLab) != length ||
  len(config.ReposGitLab) != length ||
  len(config.NamespaceGroupsGitLab) != length {
  return false
 }
 return true
}

// migrateRepositories выполняет миграцию всех репозиториев
func migrateRepositories(config Config) error {
 for i := 0; i < len(config.ReposGitHub); i++ {
  fmt.Printf("\n=== Обработка репозитория %d ===\n", i+1)

  if err := processRepository(config, i); err != nil {
   return fmt.Errorf("ошибка при обработке репозитория %s: %v", config.ReposGitHub[i], err)
  }
 }
 return nil
}

// processRepository обрабатывает один репозиторий
func processRepository(config Config, index int) error {
 // Вывод информации о репозиториях
 fmt.Printf("GitHub repo name: %s\n", config.ReposGitHub[index])
 fmt.Printf("GitHub repo url: %s%s/%s.git\n",
  config.GitServerFrom,
  config.OrganizationsGitHub[index],
  config.ReposGitHub[index])

 fmt.Printf("GitLab repo name: %s\n", config.ReposGitLab[index])
 fmt.Printf("GitLab repo url: %s%s/%s.git\n",
  config.GitServerTo,
  config.GroupsGitLab[index],
  config.ReposGitLab[index])
 fmt.Printf("GitLab group namespace id: %d\n", config.NamespaceGroupsGitLab[index])
 fmt.Printf("Глубина клонирования: %d коммитов\n", config.Depth)

 // Создание репозитория в GitLab
 if err := createGitLabProject(config, index); err != nil {
  return err
 }

 // Клонирование и миграция репозитория
 if err := cloneAndMigrateRepo(config, index); err != nil {
  return err
 }

 return nil
}

// createGitLabProject создает проект в GitLab через API
func createGitLabProject(config Config, index int) error {
 project := GitLabProject{
  Name:        config.ReposGitLab[index],
  NamespaceID: config.NamespaceGroupsGitLab[index],
 }

 // Преобразование в JSON
 jsonData, err := json.Marshal(project)
 if err != nil {
  return fmt.Errorf("ошибка маршалинга JSON: %v", err)
 }

 // Создание HTTP запроса
 url := fmt.Sprintf("https://gitlab.company-name.fr/api/v3/projects?private_token=%s", config.Token)
 req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
 if err != nil {
  return fmt.Errorf("ошибка создания запроса: %v", err)
 }
 req.Header.Set("Content-Type", "application/json")

 // Выполнение запроса
 client := &http.Client{}
 resp, err := client.Do(req)
 if err != nil {
  return fmt.Errorf("ошибка выполнения запроса: %v", err)
 }
 defer resp.Body.Close()

 if resp.StatusCode != http.StatusCreated {
  return fmt.Errorf("ошибка создания проекта, статус: %d", resp.StatusCode)
 }

> NK:
fmt.Println("✓ Проект успешно создан в GitLab")
 return nil
}

// cloneAndMigrateRepo клонирует репозиторий и переносит его в GitLab
func cloneAndMigrateRepo(config Config, index int) error {
 repoDir := config.ReposGitHub[index] + ".git"
 githubURL := fmt.Sprintf("%s%s/%s.git",
  config.GitServerFrom,
  config.OrganizationsGitHub[index],
  config.ReposGitHub[index])
 gitlabURL := fmt.Sprintf("%s%s/%s.git",
  config.GitServerTo,
  config.GroupsGitLab[index],
  config.ReposGitLab[index])

 // Клонирование репозитория с учетом глубины
 fmt.Printf("Клонирование %s...\n", githubURL)
 
 var cmd *exec.Cmd
 if config.Depth > 0 {
  fmt.Printf("Используется shallow clone (глубина: %d коммитов)\n", config.Depth)
  // Создаем временный shallow clone
  tempDir := repoDir + "-temp"
  cmd = exec.Command("git", "clone", "--depth", strconv.Itoa(config.Depth), githubURL, tempDir)
  if err := cmd.Run(); err != nil {
   return fmt.Errorf("ошибка shallow клонирования: %v", err)
  }

  // Конвертируем shallow clone в bare repository
  if err := convertToBareRepo(tempDir, repoDir); err != nil {
   os.RemoveAll(tempDir)
   return err
  }

  // Удаляем временную директорию
  if err := os.RemoveAll(tempDir); err != nil {
   return fmt.Errorf("ошибка удаления временной директории: %v", err)
  }
 } else {
  // Полное клонирование (как в оригинале)
  fmt.Println("Используется полное клонирование (вся история)")
  cmd = exec.Command("git", "clone", "--mirror", githubURL)
  if err := cmd.Run(); err != nil {
   return fmt.Errorf("ошибка клонирования: %v", err)
  }
 }

 // Смена директории и обновление remote URL
 if err := os.Chdir(repoDir); err != nil {
  return fmt.Errorf("ошибка смены директории: %v", err)
 }

 // Обновление origin URL
 cmd = exec.Command("git", "remote", "set-url", "origin", gitlabURL)
 if err := cmd.Run(); err != nil {
  return fmt.Errorf("ошибка обновления remote URL: %v", err)
 }

 // Push в GitLab
 cmd = exec.Command("git", "push", "--mirror", "-u", "origin")
 if err := cmd.Run(); err != nil {
  return fmt.Errorf("ошибка push в GitLab: %v", err)
 }

 // Возврат в родительскую директорию и удаление временной папки
 if err := os.Chdir(".."); err != nil {
  return fmt.Errorf("ошибка возврата в родительскую директорию: %v", err)
 }

 if err := os.RemoveAll(repoDir); err != nil {
  return fmt.Errorf("ошибка удаления временной папки: %v", err)
 }

 fmt.Println("✓ Репозиторий успешно мигрирован")
 return nil
}

// convertToBareRepo конвертирует обычный репозиторий в bare repository
func convertToBareRepo(sourceDir, targetDir string) error {
 // Создаем bare repository
 cmd := exec.Command("git", "init", "--bare", targetDir)
 if err := cmd.Run(); err != nil {
  return fmt.Errorf("ошибка создания bare репозитория: %v", err)
 }

 // Добавляем remote в исходный репозиторий
 cmd = exec.Command("git", "remote", "add", "origin", sourceDir+"/.git")
 cmd.Dir = targetDir
 if err := cmd.Run(); err != nil {
  return fmt.Errorf("ошибка добавления remote: %v", err)
 }

 // Fetch из исходного репозитория
 cmd = exec.Command("git", "fetch", "origin", "+refs/heads/*:refs/heads/*", "+refs/tags/*:refs/tags/*")
 cmd.Dir = targetDir
 if err := cmd.Run(); err != nil {
  return fmt.Errorf("ошибка fetch из origin: %v", err)
 }

 // Удаляем remote
 cmd = exec.Command("git", "remote", "remove", "origin")
 cmd.Dir = targetDir
 if err := cmd.Run(); err != nil {
  return fmt.Errorf("ошибка удаления remote: %v", err)
 }

 return nil
}

	
