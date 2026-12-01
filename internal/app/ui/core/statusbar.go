package core

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	ttwidget "github.com/dweymouth/fyne-tooltip/widget"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"github.com/ErikKalkoken/go-set"

	"github.com/ErikKalkoken/evebuddy/internal/app"
	"github.com/ErikKalkoken/evebuddy/internal/app/ui"
	"github.com/ErikKalkoken/evebuddy/internal/app/ui/charactermanager"
	"github.com/ErikKalkoken/evebuddy/internal/app/ui/updatestatus"
	"github.com/ErikKalkoken/evebuddy/internal/github"
	"github.com/ErikKalkoken/evebuddy/internal/icons"
	"github.com/ErikKalkoken/evebuddy/internal/xdesktop"
	"github.com/ErikKalkoken/evebuddy/internal/xsync"
	"github.com/ErikKalkoken/evebuddy/internal/xwidget"
)

const (
	clockUpdateTicker = 2 * time.Second
	versionTicker     = 3600 * time.Second
)

type eveStatus uint

const (
	eveStatusUnknown eveStatus = iota
	eveStatusOnline
	eveStatusOffline
	eveStatusError
)

type statusBar struct {
	widget.BaseWidget

	characterCount    *xwidget.TappableIconLabel
	eveClock          *xwidget.TappableIconLabel
	eveStatus         *xwidget.TappableIconLabel
	eveStatusError    string
	u                 *DesktopUI
	updateHint        *updateHint
	updateStatus      *xwidget.TappableIconLabel
	updatingIndicator *xwidget.Activity
}

func newStatusBar(u *DesktopUI) *statusBar {
	ac := xwidget.NewActivity()
	ac.SetToolTip("Synchronizing with game server...")
	a := &statusBar{
		updatingIndicator: ac,
		u:                 u,
	}
	a.ExtendBaseWidget(a)
	warningIcon := ttwidget.NewIcon(theme.NewWarningThemedResource(theme.WarningIcon()))
	warningIcon.Hide()
	a.characterCount = xwidget.NewTappableIconLabelWithTrailing(
		theme.NewThemedResource(icons.GroupSvg),
		warningIcon,
		"?",
		func() {
			charactermanager.Show(u)
		},
	)
	a.characterCount.SetToolTip("Number of characters - click to manage")
	a.u.onUpdateMissingScope = func(characterCount int) {
		if characterCount > 0 {
			warningIcon.SetToolTip(fmt.Sprintf("%d character(s) missing scope", characterCount))
			warningIcon.Show()
		} else {
			warningIcon.Hide()
		}
	}

	spacer := xwidget.NewSpacer(a.updatingIndicator.MinSize())
	a.updateStatus = xwidget.NewTappableIconLabelWithTrailing(
		theme.NewThemedResource(icons.UpdateSvg),
		container.NewStack(spacer, a.updatingIndicator),
		"?",
		func() {
			updatestatus.Show(u)
		},
	)
	a.updateStatus.SetToolTip("Current update status - click for details")

	a.eveClock = xwidget.NewTappableIconLabel(
		theme.NewThemedResource(icons.AccesstimefilledSvg),
		"?",
		a.showClockDialog,
	)
	a.eveClock.SetToolTip("Current EVE time - click to enlarge")
	a.eveStatus = xwidget.NewTappableIconLabel(theme.MediaRecordIcon(), "?", a.showEveStatusDialog)
	a.eveStatus.SetToolTip("EVE server status - click for details")
	a.updateHint = newUpdateHint(u.IsDeveloperMode(), u.MainWindow())
	a.updateHint.Hide()
	return a
}

func (a *statusBar) CreateRenderer() fyne.WidgetRenderer {
	c := container.NewVBox(
		widget.NewSeparator(),
		container.NewHBox(
			layout.NewSpacer(),
			a.updateHint,
			widget.NewSeparator(),
			a.updateStatus,
			widget.NewSeparator(),
			a.characterCount,
			widget.NewSeparator(),
			a.eveClock,
			widget.NewSeparator(),
			a.eveStatus,
		))
	return widget.NewSimpleRenderer(c)
}

func (a *statusBar) start(startupCtx context.Context) {
	// lives as long as the app; late runs are no-ops after shutdown began
	updateThrottle := newUpdateStatusThrottle(func() {
		if a.u.Signals().IsShuttingDown() {
			return // runs delayed, so Emit's shutdown guard doesn't cover it
		}
		a.updateUpdateStatus(context.Background())
	})

	// signals
	a.u.Signals().CharacterAdded.AddListener(func(ctx context.Context, _ *app.Character) {
		a.updateCharacterCount(ctx)
		updateThrottle.Trigger()
	})
	a.u.Signals().CharacterRemoved.AddListener(func(ctx context.Context, _ *app.EntityShort) {
		a.updateCharacterCount(ctx)
		updateThrottle.Trigger()
	})
	a.u.Signals().CharacterSectionUpdated.AddListener(func(_ context.Context, _ app.CharacterSectionUpdated) {
		updateThrottle.Trigger()
	})
	a.u.Signals().CorporationsChanged.AddListener(func(_ context.Context, _ struct{}) {
		updateThrottle.Trigger()
	})
	a.u.Signals().CorporationSectionUpdated.AddListener(func(_ context.Context, _ app.CorporationSectionUpdated) {
		updateThrottle.Trigger()
	})
	a.u.Signals().EveUniverseSectionUpdated.AddListener(func(_ context.Context, _ app.EveUniverseSectionUpdated) {
		updateThrottle.Trigger()
	})

	var mu sync.Mutex
	var updating set.Set[string]
	showUpdate := func(on bool) {
		if on {
			a.updatingIndicator.Start()
			a.updatingIndicator.Show()
		} else {
			a.updatingIndicator.Hide()
			a.updatingIndicator.Stop()
		}
		a.updateStatus.Refresh()
	}
	a.u.Signals().UpdateStarted.AddListener(func(_ context.Context, id string) {
		var on bool
		mu.Lock()
		updating.Add(id)
		on = updating.Size() > 0
		mu.Unlock()
		fyne.Do(func() {
			showUpdate(on)
		})
	})
	a.u.Signals().UpdateStopped.AddListener(func(_ context.Context, id string) {
		var on bool
		mu.Lock()
		updating.Delete(id)
		on = updating.Size() > 0
		mu.Unlock()
		fyne.Do(func() {
			showUpdate(on)
		})
	})
	a.updateCharacterCount(startupCtx)
	updateThrottle.Trigger()

	a.u.tasks.Go(func(ctx context.Context) {
		xsync.RunEvery(ctx, clockUpdateTicker, func(ctx context.Context) {
			fyne.Do(func() {
				if a.u.Signals().IsShuttingDown() {
					return
				}
				a.eveClock.SetText(time.Now().UTC().Format("15:04"))
			})
		})
	})
	if a.u.isOfflineMode {
		fyne.Do(func() {
			a.setEveStatus(eveStatusOffline, "OFFLINE", "Offline mode")
		})
		return
	}
	a.u.tasks.Go(func(ctx context.Context) {
		xsync.RunEvery(ctx, refreshUITick, a.updateEveStatus)
	})
	a.u.tasks.Go(func(ctx context.Context) {
		xsync.RunEvery(ctx, versionTicker, a.updateVersionHint)
	})
}

func (a *statusBar) updateVersionHint(ctx context.Context) {
	v, err := a.u.availableUpdate(ctx)
	if err != nil {
		if !app.IsContextCanceled(ctx, err) {
			slog.Error("fetch latest github version for download hint", "err", err)
		}
		return
	}
	if !v.IsRemoteNewer {
		return
	}
	fyne.Do(func() {
		if a.u.Signals().IsShuttingDown() {
			return
		}
		a.updateHint.set(v)
		a.updateHint.Show()
	})
}

func (a *statusBar) updateEveStatus(ctx context.Context) {
	set := func(status eveStatus, title string, errorMessage string) {
		fyne.Do(func() {
			if a.u.Signals().IsShuttingDown() {
				return
			}
			a.setEveStatus(status, title, errorMessage)
		})
	}

	if a.u.isOfflineMode {
		return
	}

	if a.u.ess.IsDailyDowntime() {
		s := fmt.Sprintf(
			"Offline during planned daily downtime:\n%s",
			a.u.ess.DailyDowntime(),
		)
		set(eveStatusOffline, "OFFLINE", s)
		a.u.isOffline.Store(true)
		return
	}

	status, err := a.u.ess.Fetch(ctx)
	if app.IsContextCanceled(ctx, err) {
		return
	}
	if err != nil {
		slog.Error("Failed to fetch ESI status", "err", err)
		set(eveStatusError, "ERROR", a.u.ErrorDisplay(err))
		return
	}
	if !status.IsOK() {
		set(eveStatusOffline, "OFFLINE", status.ErrorMessage)
		a.u.isOffline.Store(true)
		return
	}

	p := message.NewPrinter(language.English)
	set(eveStatusOnline, p.Sprintf("%d players", status.PlayerCount), "")
	a.u.isOffline.Store(false)
}

func (a *statusBar) updateCharacterCount(ctx context.Context) {
	ids, err := a.u.cs.ListCharacterIDs(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		slog.Error("updating character count", "error", err)
		return
	}
	s := strconv.Itoa(ids.Size())
	fyne.Do(func() {
		a.characterCount.SetText(s)
	})
}

func (a *statusBar) updateUpdateStatus(_ context.Context) {
	if a.u.isUpdateDisabled.Load() || a.u.ess.IsDailyDowntime() {
		fyne.Do(func() {
			if a.u.Signals().IsShuttingDown() {
				return
			}
			a.updateStatus.SetTextAndImportance("OFF", widget.MediumImportance)
		})
		return
	}
	x := a.u.StatusCache().Summary()
	fyne.Do(func() {
		if a.u.Signals().IsShuttingDown() {
			return
		}
		a.updateStatus.SetTextAndImportance(x.DisplayShort(), x.Status().ToImportance())
	})
}

func (a *statusBar) showClockDialog() {
	formatNow := func() string {
		return time.Now().UTC().Format("15:04:05")
	}
	clock := widget.NewLabel(formatNow()) // shows the time even before the first tick
	clock.SizeName = theme.SizeNameHeadingText
	d := dialog.NewCustom("EVE Clock", "Close", clock, a.u.MainWindow())
	xdesktop.DisableShortcutsForDialog(d, a.u.MainWindow())
	dialogCtx, dialogCancel := context.WithCancel(context.Background())
	d.SetOnClosed(dialogCancel)
	a.u.Go(func(ctx context.Context) {
		if dialogCtx.Err() != nil {
			return // dialog closed before the job started
		}
		// Ends when the dialog is closed or the app shuts down.
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		stop := context.AfterFunc(dialogCtx, cancel)
		defer stop()
		xsync.RunEvery(ctx, time.Second, func(_ context.Context) {
			s := formatNow()
			fyne.Do(func() {
				if a.u.Signals().IsShuttingDown() {
					return
				}
				clock.SetText(s)
			})
		})
	})
	d.Show()
}

func (a *statusBar) showEveStatusDialog() {
	var i widget.Importance
	var text string
	if a.eveStatusError == "" {
		text = "No error detected"
		i = widget.MediumImportance
	} else {
		text = a.eveStatusError
		i = widget.DangerImportance
	}
	lb := widget.NewLabel(text)
	lb.Wrapping = fyne.TextWrapWord
	lb.Importance = i
	d := dialog.NewCustom("ESI status", "OK", lb, a.u.MainWindow())
	xdesktop.DisableShortcutsForDialog(d, a.u.MainWindow())
	d.Show()
	d.Resize(fyne.Size{Width: 400, Height: 200})
}

func (a *statusBar) setEveStatus(status eveStatus, title, errorMessage string) {
	a.eveStatusError = errorMessage
	r1 := theme.MediaRecordIcon()
	var r2 fyne.Resource
	switch status {
	case eveStatusOnline:
		r2 = theme.NewSuccessThemedResource(r1)
	case eveStatusError:
		r2 = theme.NewErrorThemedResource(r1)
	case eveStatusOffline:
		r2 = theme.NewWarningThemedResource(r1)
	case eveStatusUnknown:
		r2 = theme.NewDisabledResource(r1)
	}
	a.eveStatus.SetLeading(r2)
	a.eveStatus.SetText(title)
}

type updateHint struct {
	widget.BaseWidget

	current         *widget.Label
	isDeveloperMode bool
	latest          *widget.Label
	window          fyne.Window
}

func newUpdateHint(isDeveloperMode bool, window fyne.Window) *updateHint {
	w := &updateHint{
		current:         widget.NewLabel(""),
		isDeveloperMode: isDeveloperMode,
		latest:          widget.NewLabel(""),
		window:          window,
	}
	w.ExtendBaseWidget(w)
	return w
}

func (w *updateHint) set(v github.VersionInfo) {
	w.current.SetText(v.Local)
	w.latest.SetText(v.Latest)
}

func (w *updateHint) CreateRenderer() fyne.WidgetRenderer {
	l := xwidget.NewCustomHyperlink("Update available", func() {
		c := container.NewVBox(
			container.NewHBox(widget.NewLabel("Latest version:"), layout.NewSpacer(), w.latest),
			container.NewHBox(widget.NewLabel("You have:"), layout.NewSpacer(), w.current),
			xwidget.NewStandardSpacer(),
		)
		u := ui.RepoURL().JoinPath("releases")
		d := dialog.NewCustomConfirm(
			"Update available", "Download", "Close", c, func(ok bool) {
				if !ok {
					return
				}
				if err := fyne.CurrentApp().OpenURL(u); err != nil {
					ui.ShowErrorAndLog("Failed to open download page", err, w.isDeveloperMode, w.window)
				}
			},
			w.window,
		)
		xdesktop.DisableShortcutsForDialog(d, w.window)
		d.Show()
	})
	c := container.NewHBox(l, widget.NewSeparator())
	return widget.NewSimpleRenderer(c)
}
