package voice

import (
	"embed"
	"errors"
	"fmt"
	"slices"
)

/*
ErrUnknown means there is no such voice or language.
*/
var ErrUnknown = errors.New("voice: there is no such voice or language")

/*
Voice is one a workspace may pick. ID is what Fish Audio calls it.
*/
type Voice struct {
	Key   string
	Name  string
	About string
	ID    string
}

/*
Voices are the ones to pick from, the default first. Each was listened
to before it got here, and each speaks every language.
*/
func Voices() []Voice {
	return []Voice{
		{Key: "ethan", Name: "Ethan", About: "Warm and steady", ID: "536d3a5e000945adb7038665781a4aca"},
		{Key: "hannah", Name: "Hannah", About: "Clear and friendly", ID: "9a9cf47702da476aa4629e2506d4a857"},
		{Key: "adrian", Name: "Adrian", About: "Deep and calm", ID: "bf322df2096a46f18c579d0baa36f41d"},
		{Key: "sarah", Name: "Sarah", About: "Bright and upbeat", ID: "933563129e564b19a115bedd57b7406a"},
		{Key: "rachel", Name: "Rachel", About: "Calm and caring", ID: "c2c82b7d839d481faefc8ac4cbbf7111"},
		{Key: "caleb", Name: "Caleb", About: "Friendly and smooth", ID: "274434b3256f4e4cb35f8fc9fd54c1b8"},
		{Key: "margaret", Name: "Margaret", About: "British and expressive", ID: "22220edad3e748d386b68377ae0fe0f2"},
		{Key: "jessica", Name: "Jessica", About: "Soft and playful", ID: "196d7ee2f07149e6832d267b474ee715"},
	}
}

/*
Find returns the voice with a key.
*/
func Find(key string) (Voice, error) {
	for _, v := range Voices() {
		if v.Key == key {
			return v, nil
		}
	}

	return Voice{}, ErrUnknown
}

/*
Language is one narration can be spoken in. Name is what its own
speakers call it, English what a model is told to write in, and Sample
what a voice says when somebody listens to it before picking.
*/
type Language struct {
	Code    string
	Name    string
	English string
	Sample  string
}

/*
Languages are the ones the voices read numbers and dates in as a speaker
would, the default first.
*/
func Languages() []Language {
	return []Language{
		{"en", "English", "English", "Open your project, then choose who can see it."},
		{"es", "Español", "Spanish", "Abre tu proyecto y elige quién puede verlo."},
		{"fr", "Français", "French", "Ouvrez votre projet, puis choisissez qui peut le voir."},
		{"de", "Deutsch", "German", "Öffne dein Projekt und wähle, wer es sehen kann."},
		{"pt", "Português", "Portuguese", "Abra o seu projeto e escolha quem pode vê-lo."},
		{"ru", "Русский", "Russian", "Откройте проект и выберите, кто может его видеть."},
		{"ar", "العربية", "Arabic", "افتح مشروعك ثم اختر من يمكنه رؤيته."},
		{"hi", "हिन्दी", "Hindi", "अपना प्रोजेक्ट खोलें, फिर चुनें कि इसे कौन देख सकता है।"},
		{"zh", "中文", "Chinese (simplified)", "打开你的项目，然后选择谁可以看到它。"},
		{"ja", "日本語", "Japanese", "プロジェクトを開いて、誰が見られるかを選びます。"},
		{"ko", "한국어", "Korean", "프로젝트를 열고 누가 볼 수 있는지 선택하세요."},
	}
}

/*
FindLanguage returns the language with a code.
*/
func FindLanguage(code string) (Language, error) {
	list := Languages()

	i := slices.IndexFunc(list, func(l Language) bool { return l.Code == code })
	if i < 0 {
		return Language{}, ErrUnknown
	}

	return list[i], nil
}

//go:embed samples/*.mp3
var samples embed.FS

/*
Sample is a voice saying the sample of a language, as an MP3 file. The
samples are recorded once and come with dimmi, so listening to a voice
costs nothing.
*/
func Sample(key, code string) ([]byte, error) {
	v, err := Find(key)
	if err != nil {
		return nil, err
	}

	l, err := FindLanguage(code)
	if err != nil {
		return nil, err
	}

	raw, err := samples.ReadFile("samples/" + v.Key + "-" + l.Code + ".mp3")
	if err != nil {
		return nil, fmt.Errorf("read a voice sample: %w", err)
	}

	return raw, nil
}
