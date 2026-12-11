package blocks

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// SignupFormProps configures SignupForm. Pass signals to observe the entered
// values; nil fields are created by the block. OnSubmit runs with the
// validated values after the completion state is shown.
type SignupFormProps struct {
	Name      *ui.Signal[string]
	Email     *ui.Signal[string]
	Password  *ui.Signal[string]
	Agree     *ui.Signal[bool]
	Submitted *ui.Signal[bool]
	OnSubmit  func(name, email, password string)
}

func validEmail(v string) bool {
	at := strings.IndexByte(v, '@')
	return at > 0 && at < len(v)-1 && strings.Contains(v[at+1:], ".")
}

func passwordScore(v string) float32 {
	score := float32(0)
	if len(v) >= 8 {
		score++
	}
	if strings.ContainsAny(v, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") && strings.ContainsAny(v, "abcdefghijklmnopqrstuvwxyz") {
		score++
	}
	if strings.ContainsAny(v, "0123456789") {
		score++
	}
	if strings.ContainsAny(v, "!@#$%^&*()-_=+") {
		score++
	}
	return score / 4
}

func passwordLabel(score float32) string {
	switch {
	case score >= 0.99:
		return "Strong password"
	case score >= 0.5:
		return "Good password"
	case score > 0:
		return "Add length and a symbol"
	default:
		return "At least 8 characters"
	}
}

func signupReady(p SignupFormProps) bool {
	return strings.TrimSpace(p.Name.Get()) != "" && validEmail(p.Email.Get()) &&
		passwordScore(p.Password.Get()) >= 0.25 && p.Agree.Get()
}

// SignupForm adapts Arc's sign-up page: native fields carry their own
// validation and editing, and the strength meter and completion state follow
// the same signals as the form.
func SignupForm(p SignupFormProps) ui.Element {
	if p.Name == nil {
		p.Name = ui.NewSignal("")
	}
	if p.Email == nil {
		p.Email = ui.NewSignal("")
	}
	if p.Password == nil {
		p.Password = ui.NewSignal("")
	}
	if p.Agree == nil {
		p.Agree = ui.NewSignal(false)
	}
	if p.Submitted == nil {
		p.Submitted = ui.NewSignal(false)
	}

	card := panel(false).Style(s.Of(myarc.CardStyle, s.Width(380), s.Gap(12)))
	card.Children(func() {
		ui.Show(p.Submitted,
			func() {
				eyebrow("Welcome")
				ui.Text("Your account is ready").Style(s.FontSize(20), s.FontWeight(s.Semibold))
				ui.Text("We sent a confirmation to your inbox.").Style(myarc.MutedStyle)
				action("Back to form", func() { p.Submitted.Set(false) })
			},
			func() {
				heading("Create your account", "Start with the basics. You can change everything later.")
				myarc.Input(p.Name, myarc.InputProps{
					Label:       "Full name",
					Placeholder: "Ada Lovelace",
					Invalid:     func() bool { return len(p.Name.Get()) > 0 && strings.TrimSpace(p.Name.Get()) == "" },
				})
				myarc.Input(p.Email, myarc.InputProps{
					Label:       "Email",
					Placeholder: "you@example.com",
					Invalid:     func() bool { v := p.Email.Get(); return v != "" && !validEmail(v) },
				})
				myarc.Input(p.Password, myarc.InputProps{
					Label:       "Password",
					Placeholder: "At least 8 characters",
					Invalid: func() bool {
						v := p.Password.Get()
						return v != "" && passwordScore(v) < 0.25
					},
				})
				ui.Text(func() string { return passwordLabel(passwordScore(p.Password.Get())) }).
					Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
				myarc.Progress(func() float64 { return float64(passwordScore(p.Password.Get())) })
				myarc.Checkbox(p.Agree, "I agree to the terms", myarc.ChoiceProps{})
				ui.Text(func() string {
					if validEmail(p.Email.Get()) || p.Email.Get() == "" {
						return ""
					}
					return "Enter a valid email address"
				}).Style(s.Of(s.TextColor(s.Palette.Danger), s.FontSize(12)))
				myarc.SubmitButton("Create account", myarc.ButtonProps{
					Disabled: func() bool { return !signupReady(p) },
					OnClick: func() {
						if !signupReady(p) {
							return
						}
						p.Submitted.Set(true)
						if p.OnSubmit != nil {
							p.OnSubmit(p.Name.Peek(), p.Email.Peek(), p.Password.Peek())
						}
					},
				})
			},
		)
	})
	return card
}

// SignInProps holds the three steps of the sign-in card: email, code and the
// signed-in confirmation.
type SignInProps struct {
	Email      *ui.Signal[string]
	Code       *ui.Signal[string]
	Step       *ui.Signal[int]
	OnSendCode func(email string)
	OnVerify   func(code string)
}

// SignIn adapts Arc's email-to-code card to a native MyGo view. The step
// signal changes which fields are built; every field stays bound to its
// signal and the code is checked by the caller.
func SignIn(p SignInProps) ui.Element {
	if p.Email == nil {
		p.Email = ui.NewSignal("")
	}
	if p.Code == nil {
		p.Code = ui.NewSignal("")
	}
	if p.Step == nil {
		p.Step = ui.NewSignal(0)
	}
	card := panel(false).Style(s.Of(myarc.CardStyle, s.Width(340)))
	card.Children(func() {
		eyebrow("Account")
		ui.DynamicOn(p.Step.Get, func(step int) {
			switch step {
			case 0:
				heading("Sign in", "We'll send a six digit code to your email.")
				myarc.Input(p.Email, myarc.InputProps{
					Label:       "Email",
					Placeholder: "you@example.com",
					OnSubmit: func() {
						if validEmail(p.Email.Peek()) {
							p.Step.Set(1)
							if p.OnSendCode != nil {
								p.OnSendCode(p.Email.Peek())
							}
						}
					},
				})
				myarc.SubmitButton("Continue", myarc.ButtonProps{
					Disabled: func() bool { return !validEmail(p.Email.Get()) },
					OnClick: func() {
						p.Step.Set(1)
						if p.OnSendCode != nil {
							p.OnSendCode(p.Email.Peek())
						}
					},
				})
			case 1:
				heading("Check your inbox", "")
				ui.Textf("Enter the code we sent to %s.", p.Email).Style(s.Of(myarc.MutedStyle, s.FontSize(14)))
				myarc.Input(p.Code, myarc.InputProps{
					Label:       "Verification code",
					Placeholder: "123456",
					OnSubmit: func() {
						if len(p.Code.Peek()) >= 6 {
							p.Step.Set(2)
							if p.OnVerify != nil {
								p.OnVerify(p.Code.Peek())
							}
						}
					},
				})
				ui.Row().Style(s.Gap(10)).Children(func() {
					myarc.SubmitButton("Verify", myarc.ButtonProps{
						Disabled: func() bool { return len(p.Code.Get()) < 6 },
						OnClick: func() {
							p.Step.Set(2)
							if p.OnVerify != nil {
								p.OnVerify(p.Code.Peek())
							}
						},
					})
					action("Use another email", func() { p.Step.Set(0) })
				})
			default:
				heading("Welcome back", "You're signed in and ready to go.")
			}
		})
	})
	return card
}

// LoginCenteredProps configures the passkey-first centered login card.
type LoginCenteredProps struct {
	Email      *ui.Signal[string]
	Code       *ui.Signal[string]
	Step       *ui.Signal[int]
	OnPasskey  func()
	OnSendCode func(email string)
	OnVerify   func(code string)
}

// LoginCentered adapts Arc's centered login: the rings and card are native
// boxes, and the passkey, email and code steps share one step signal.
func LoginCentered(p LoginCenteredProps) ui.Element {
	if p.Email == nil {
		p.Email = ui.NewSignal("")
	}
	if p.Code == nil {
		p.Code = ui.NewSignal("")
	}
	if p.Step == nil {
		p.Step = ui.NewSignal(0)
	}
	stage := ui.ZStack().Style(s.Of(s.Padding(40), s.MinHeight(300)))
	stage.Children(func() {
		for _, size := range []float32{320, 240, 160} {
			ui.Box().Style(s.Of(
				s.Width(size), s.Height(size), s.Radius(999),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.Opacity(0.5),
			))
		}
		ui.Column().Style(s.Of(
			myarc.CardStyle, s.Width(300), s.Gap(12), s.Align(s.Stretch),
			s.Shadow(s.BoxShadow{Y: 12, Blur: 32, Color: s.RGBA(0, 0, 0, 0.12)}),
		)).Children(func() {
			eyebrow("Welcome")
			ui.DynamicOn(p.Step.Get, func(step int) {
				switch step {
				case 0:
					heading("Sign in", "The fastest way back to your workspace.")
					myarc.SubmitButton("Continue with a passkey", myarc.ButtonProps{
						OnClick: func() {
							if p.OnPasskey != nil {
								p.OnPasskey()
							}
							p.Step.Set(2)
						},
					})
					ui.Text("or").Style(s.Of(myarc.MutedStyle, s.Align(s.Center), s.FontSize(12)))
					action("Continue with email", func() { p.Step.Set(1) })
				case 1:
					heading("Email address", "We'll send a six digit code next.")
					myarc.Input(p.Email, myarc.InputProps{Label: "Email", Placeholder: "you@example.com"})
					ui.Row().Style(s.Gap(10)).Children(func() {
						myarc.SubmitButton("Send code", myarc.ButtonProps{
							Disabled: func() bool { return !validEmail(p.Email.Get()) },
							OnClick: func() {
								p.Step.Set(2)
								if p.OnSendCode != nil {
									p.OnSendCode(p.Email.Peek())
								}
							},
						})
						action("Back", func() { p.Step.Set(0) })
					})
				default:
					heading("Enter your code", "Check your inbox to finish signing in.")
					myarc.Input(p.Code, myarc.InputProps{Label: "Verification code", Placeholder: "123456"})
					myarc.SubmitButton("Sign in", myarc.ButtonProps{
						Disabled: func() bool { return len(p.Code.Get()) < 6 },
						OnClick: func() {
							if p.OnVerify != nil {
								p.OnVerify(p.Code.Peek())
							}
						},
					})
				}
			})
		})
	})
	return stage
}

// OTPInputProps configures the six digit verification field.
type OTPInputProps struct {
	Code       *ui.Signal[string]
	Length     int
	Invalid    func() bool
	OnComplete func(code string)
}

// OTPInput adapts Arc's OTP field with native one-line text inputs. Digits
// pasted into any box spread across the following boxes, Backspace steps
// backwards and the arrows move between boxes; Code holds the joined value.
func OTPInput(p OTPInputProps) ui.Element {
	n := p.Length
	if n <= 0 {
		n = 6
	}
	if p.Code == nil {
		p.Code = ui.NewSignal("")
	}
	digits := make([]*ui.Signal[string], n)
	fields := make([]*ui.TextInputElement, n)
	for i := range digits {
		digits[i] = ui.NewSignal("")
	}

	sync := func() {
		var b strings.Builder
		full := true
		for _, d := range digits {
			v := d.Peek()
			if v == "" {
				full = false
			}
			b.WriteString(v)
		}
		code := b.String()
		p.Code.Set(code)
		if full && p.OnComplete != nil {
			p.OnComplete(code)
		}
	}

	changed := func(i int) {
		raw := digits[i].Peek()
		typed := make([]rune, 0, len(raw))
		for _, r := range raw {
			if r >= '0' && r <= '9' {
				typed = append(typed, r)
			}
		}
		for j, r := range typed {
			if i+j < n {
				digits[i+j].Set(string(r))
			}
		}
		if len(typed) == 0 {
			digits[i].Set("")
		}
		sync()
		next := i + len(typed)
		if next >= n {
			next = n - 1
		}
		fields[next].Focus()
	}

	row := ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Center)))
	row.Children(func() {
		for i := range n {
			idx := i
			field := ui.TextInput(digits[idx])
			if idx == 0 {
				field.Label("Verification code")
			} else {
				field.Label(fmt.Sprintf("Digit %d", idx+1))
			}
			attrs := []s.Attr{
				s.Width(42), s.Padding(8, 0), s.Radius(myarc.CornerRadius(myarc.SizeMD)),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.Align(s.Center), s.FontSize(18), s.FocusVisible(s.BorderWidth(2), s.BorderColor(s.Palette.Focus)),
			}
			if p.Invalid != nil {
				attrs = append(attrs, s.When(p.Invalid, s.BorderColor(s.Palette.Danger)))
			}
			field.Style(s.Of(attrs...))
			field.OnChange(func() { changed(idx) })
			field.OnTextKey(func(k ui.TextKey) bool {
				switch k.Key {
				case ui.KeyBackspace:
					if digits[idx].Peek() == "" && idx > 0 {
						digits[idx-1].Set("")
						fields[idx-1].Focus()
						sync()
						return true
					}
				case ui.KeyLeft:
					if idx > 0 {
						fields[idx-1].Focus()
						return true
					}
				case ui.KeyRight:
					if idx < n-1 {
						fields[idx+1].Focus()
						return true
					}
				}
				return false
			})
			fields[idx] = field
		}
	})
	return row
}
