package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/chromedp"
)

/*
document.getElementById("securitycode").value = "`+code+`";
					document.getElementById("securitycode").dispatchEvent(new Event('input',{bubbles:true}));
					document.getElementById("securitycode").dispatchEvent(new Event('change',{bubbles:true}));
*/

type Request struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func GetSecurityCode() string {

	const url = "https://itfrandevu.istanbul.edu.tr/"

	client := &http.Client{}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal(err)
		return ""
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
		return ""
	}
	defer resp.Body.Close()

	/*
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Fatal(err)
			return ""
		}
		fmt.Println(string(body))
	*/

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		log.Fatal(err)
		return ""
	}

	value, _ := doc.Find("#SecureImage").Attr("data-val")
	return value
}

func main() {
	var code string

	dir, err := os.MkdirTemp("", "chromedp-example")

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
		chromedp.Flag("disable-gpu", false),
		chromedp.Flag("start-maximized", true),
		chromedp.UserDataDir(dir),

		chromedp.ExecPath("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx, chromedp.WithLogf(log.Printf))
	defer cancel()

	err = chromedp.Run(ctx,
		chromedp.Navigate("https://itfrandevu.istanbul.edu.tr/"),

		// input doldur
		chromedp.SendKeys(`#uyruk`, "1", chromedp.ByID),
		chromedp.SendKeys(`#idnumber`, "37414713752", chromedp.ByID),
		chromedp.SendKeys(`#phonenumber`, "5537724868", chromedp.ByID),
		chromedp.SendKeys(`#fathername`, "Kafer", chromedp.ByID),
		chromedp.SendKeys(`#birthyear`, "30.07.2002", chromedp.ByID),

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

	fmt.Println(code)

	if err != nil {
		log.Fatal(err)
	}

}
