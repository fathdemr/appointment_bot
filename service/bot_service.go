package service

import (
	"context"
	"exampleBot/config"
	"log"
	"os"
	"time"

	"github.com/chromedp/chromedp"
)

func InitConfiguration() (context.Context, context.CancelFunc) {

	dir, err := os.MkdirTemp("", "chromedp-example")
	if err != nil {
		log.Fatal(err)
	}

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
		chromedp.Flag("disable-gpu", false),
		chromedp.Flag("start-maximized", true),
		chromedp.UserDataDir(dir),

		chromedp.ExecPath(config.ChromePath),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancel := chromedp.NewContext(allocCtx, chromedp.WithDebugf(log.Printf))

	return ctx, cancel
}

func Run(ctx context.Context) error {
	var code string

	err := chromedp.Run(ctx,
		chromedp.Navigate(config.URL),

		// input doldur
		chromedp.SendKeys(`#uyruk`, config.Uyruk, chromedp.ByID),
		chromedp.SendKeys(`#idnumber`, config.IdNumber, chromedp.ByID),
		chromedp.SendKeys(`#phonenumber`, config.PhoneNumber, chromedp.ByID),
		chromedp.SendKeys(`#fathername`, config.FatherName, chromedp.ByID),
		chromedp.SendKeys(`#birthyear`, config.BirthYear, chromedp.ByID),

		chromedp.AttributeValue(`#skod`, "value", &code, nil, chromedp.ByID),

		//captcha from DOM
		chromedp.ActionFunc(func(ctx context.Context) error {
			return chromedp.Evaluate(`
                var input = document.getElementById("securitycode");
                input.focus();
                input.value = "`+code+`";
                input.dispatchEvent(new Event('focus', {bubbles: true}));
                input.dispatchEvent(new Event('input', {bubbles: true}));
                input.dispatchEvent(new Event('change', {bubbles: true}));
                input.dispatchEvent(new Event('blur', {bubbles: true}));
            `, nil).Do(ctx)
		}),

		// login buton
		chromedp.Sleep(2*time.Second),
		chromedp.Click(`#login`, chromedp.ByID),
		chromedp.Sleep(3*time.Second),
		chromedp.Click(`#normalRandevu`),
		chromedp.Sleep(3*time.Second),

		//ŞUBE SEÇİMİ
		chromedp.Evaluate(`
					document.querySelector('[data-sube="3"]').click();
					`, nil),

		chromedp.Sleep(2*time.Second),
		chromedp.Evaluate(`document.querySelector('[data-key="vTspHqpoOSVFAQtDMatkxg=="]').click();`, nil),

		chromedp.Sleep(2*time.Second),
		chromedp.Evaluate(`document.querySelector('[data-ad="Göz Hastalıkları GLOKOM 1. Poliklinik (İTF Vatan Yerleşkesi)"]').click();`, nil),

		chromedp.Sleep(20*time.Second),
	)
	if err != nil {
		return err
	}
	return nil
}
