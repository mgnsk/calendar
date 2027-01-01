package handler_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	ics "github.com/arran4/golang-ical"
	"github.com/mgnsk/calendar/domain"
	"github.com/mgnsk/calendar/handler"
	"github.com/mgnsk/calendar/model"
	"github.com/mmcdole/gofeed"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gcustom"
	. "github.com/onsi/gomega/gstruct"
	. "github.com/onsi/gomega/success"
)

var _ = Describe("RSS feed output", func() {
	var (
		server *httptest.Server
	)

	BeforeEach(func(ctx SpecContext) {
		By("creating settings", func() {
			Expect(model.InsertSettings(ctx, db, domain.NewDefaultSettings())).To(Succeed())
		})

		mux := http.NewServeMux()
		h := handler.NewFeedHandler(db)
		h.Register(mux)

		server = httptest.NewServer(mux)
		DeferCleanup(server.Close)
	})

	When("events don't exist", func() {
		DescribeTable("feed types",
			func(feedType, path, contentType string) {
				r := Successfully(server.Client().Get(server.URL + path))
				defer func() {
					Expect(r.Body.Close()).To(Succeed())
				}()

				Expect(r.StatusCode).To(Equal(http.StatusOK))
				Expect(r.Header).To(ContainMap(http.Header{
					"Content-Type":        {contentType},
					"Content-Disposition": {`attachment; filename="feed.rss"`},
				}))

				fp := gofeed.NewParser()
				feed := Successfully(fp.Parse(r.Body))

				fields := Fields{
					"FeedType":    Equal(string(feedType)),
					"Title":       Equal("My Awesome Events"),
					"Description": Equal("All the awesome events in one place!"),
					"Items":       BeEmpty(),
				}

				Expect(feed).To(PointTo(MatchFields(IgnoreExtras, fields)))
			},

			Entry(
				"RSS feed",
				"rss",
				"/feed",
				"application/rss+xml; charset=utf-8",
			),
		)
	})

	When("events exist", func() {
		JustBeforeEach(func(ctx SpecContext) {
			By("inserting events", func() {
				Expect(model.InsertEvent(ctx, db, event1)).To(Succeed())
				Expect(model.InsertEvent(ctx, db, event2)).To(Succeed())
				Expect(model.InsertEvent(ctx, db, event3)).To(Succeed())
			})
		})

		DescribeTable("feed types",
			func(feedType, path, contentType string) {
				r := Successfully(server.Client().Get(server.URL + path))
				defer func() {
					Expect(r.Body.Close()).To(Succeed())
				}()

				Expect(r.StatusCode).To(Equal(http.StatusOK))
				Expect(r.Header).To(ContainMap(http.Header{
					"Content-Type":        {contentType},
					"Content-Disposition": {`attachment; filename="feed.rss"`},
				}))

				fp := gofeed.NewParser()
				feed := Successfully(fp.Parse(r.Body))

				fields := Fields{
					"FeedType":    Equal(string(feedType)),
					"Title":       Equal("My Awesome Events"),
					"Description": Equal("All the awesome events in one place!"),
					"Items": HaveExactElements(
						PointTo(MatchFields(IgnoreExtras, Fields{
							"Title":           Equal(event1.Title),
							"Description":     Equal(fmt.Sprintf("%s\n\n%s", event1.StartAt.Format(time.RFC1123Z), event1.Description)),
							"Content":         Not(BeEmpty()),
							"PublishedParsed": PointTo(BeTemporally("~", event1.GetCreatedAt(), time.Second)),
							"GUID":            Equal(event1.ID.String()),
							"Link":            Equal(event1.URL),
						})),
						PointTo(MatchFields(IgnoreExtras, Fields{
							"Title":           Equal(event2.Title),
							"Description":     Equal(fmt.Sprintf("%s\n\n%s", event2.StartAt.Format(time.RFC1123Z), event2.Description)),
							"Content":         Not(BeEmpty()),
							"PublishedParsed": PointTo(BeTemporally("~", event2.GetCreatedAt(), time.Second)),
							"GUID":            Equal(event2.ID.String()),
							"Link":            Equal(event2.URL),
						})),
						PointTo(MatchFields(IgnoreExtras, Fields{
							"Title":           Equal(event3.Title),
							"Description":     Equal(fmt.Sprintf("%s\n\n%s", event3.StartAt.Format(time.RFC1123Z), event3.Description)),
							"Content":         Not(BeEmpty()),
							"PublishedParsed": PointTo(BeTemporally("~", event3.GetCreatedAt(), time.Second)),
							"GUID":            Equal(event3.ID.String()),
							"Link":            Equal(event3.URL),
						})),
					),
				}

				Expect(feed).To(PointTo(MatchFields(IgnoreExtras, fields)))
			},

			Entry(
				"RSS feed",
				"rss",
				"/feed",
				"application/rss+xml; charset=utf-8",
			),
		)
	})
})

var _ = Describe("iCal feed output", func() {
	var (
		server *httptest.Server
	)

	BeforeEach(func(ctx SpecContext) {
		By("creating settings", func() {
			Expect(model.InsertSettings(ctx, db, domain.NewDefaultSettings())).To(Succeed())
		})

		mux := http.NewServeMux()
		h := handler.NewFeedHandler(db)
		h.Register(mux)

		server = httptest.NewServer(mux)
		DeferCleanup(server.Close)
	})

	When("events don't exist", func() {
		Specify("iCal feed", func() {
			r := Successfully(server.Client().Get(server.URL + "/calendar.ics"))
			defer func() {
				Expect(r.Body.Close()).To(Succeed())
			}()

			Expect(r.StatusCode).To(Equal(http.StatusOK))
			Expect(r.Header).To(ContainMap(http.Header{
				"Content-Type":        {"text/calendar; charset=utf-8"},
				"Content-Disposition": {`attachment; filename="calendar.ics"`},
			}))

			cal := Successfully(ics.ParseCalendar(r.Body))

			Expect(cal.CalendarProperties).To(ContainElements(
				HaveField("BaseProperty", MatchFields(IgnoreExtras, Fields{
					"IANAToken": Equal("METHOD"),
					"Value":     Equal("PUBLISH"),
				})),
				HaveField("BaseProperty", MatchFields(IgnoreExtras, Fields{
					"IANAToken": Equal("NAME"),
					"Value":     Equal("My Awesome Events"),
				})),
				HaveField("BaseProperty", MatchFields(IgnoreExtras, Fields{
					"IANAToken": Equal("DESCRIPTION"),
					"Value":     Equal("All the awesome events in one place!"),
				})),
			))

			Expect(cal.Events()).To(BeEmpty())
		})
	})

	When("events exist", func() {
		JustBeforeEach(func(ctx SpecContext) {
			By("inserting events", func() {
				Expect(model.InsertEvent(ctx, db, event1)).To(Succeed())
				Expect(model.InsertEvent(ctx, db, event2)).To(Succeed())
				Expect(model.InsertEvent(ctx, db, event3)).To(Succeed())
			})
		})

		Specify("iCal feed", func() {
			r := Successfully(server.Client().Get(server.URL + "/calendar.ics"))
			defer func() {
				Expect(r.Body.Close()).To(Succeed())
			}()

			Expect(r.StatusCode).To(Equal(http.StatusOK))
			Expect(r.Header).To(ContainMap(http.Header{
				"Content-Type":        {"text/calendar; charset=utf-8"},
				"Content-Disposition": {`attachment; filename="calendar.ics"`},
			}))

			cal := Successfully(ics.ParseCalendar(r.Body))

			Expect(cal.CalendarProperties).To(ContainElements(
				HaveField("BaseProperty", MatchFields(IgnoreExtras, Fields{
					"IANAToken": Equal("METHOD"),
					"Value":     Equal("PUBLISH"),
				})),
				HaveField("BaseProperty", MatchFields(IgnoreExtras, Fields{
					"IANAToken": Equal("NAME"),
					"Value":     Equal("My Awesome Events"),
				})),
				HaveField("BaseProperty", MatchFields(IgnoreExtras, Fields{
					"IANAToken": Equal("DESCRIPTION"),
					"Value":     Equal("All the awesome events in one place!"),
				})),
			))

			var matchers []any

			for _, target := range []*domain.Event{event1, event2, event3} {
				matchers = append(matchers, MakeMatcher(func(ev *ics.VEvent) (bool, error) {
					Expect(Successfully(ev.GetLastModifiedAt())).To(BeTemporally("~", target.GetCreatedAt(), time.Second))
					Expect(Successfully(ev.GetStartAt())).To(BeTemporally("~", target.StartAt, time.Second))
					Expect(Successfully(ev.GetEndAt())).To(BeTemporally("~", target.StartAt.Add(time.Hour), time.Second))

					summary := ev.GetProperty(ics.ComponentPropertySummary)
					Expect(summary.Value).To(Equal(target.Title))

					location := ev.GetProperty(ics.ComponentPropertyLocation)
					Expect(location.Value).To(Equal(target.Location))

					geo := ev.GetProperty(ics.ComponentPropertyGeo)
					Expect(geo.Value).To(Equal("59.436962;24.753574"))

					url := ev.GetProperty(ics.ComponentPropertyUrl)
					Expect(url.Value).To(Equal(target.URL))

					desc := ev.GetProperty(ics.ComponentPropertyDescription)
					Expect(desc.Value).To(Equal(target.Description))

					return true, nil
				}))
			}

			Expect(cal.Events()).To(HaveExactElements(matchers...))
		})
	})

	When("an event contains CRLF line breaks and control characters", func() {
		JustBeforeEach(func(ctx SpecContext) {
			ev := *event1
			ev.Description = "Line one\r\nLine two\x07\x1f"
			Expect(model.InsertEvent(ctx, db, &ev)).To(Succeed())
		})

		Specify("iCal feed normalizes line breaks and strips control characters", func() {
			r := Successfully(server.Client().Get(server.URL + "/calendar.ics"))
			defer func() {
				Expect(r.Body.Close()).To(Succeed())
			}()
			Expect(r.StatusCode).To(Equal(http.StatusOK))

			cal := Successfully(ics.ParseCalendar(r.Body))
			Expect(cal.Events()).To(HaveLen(1))

			desc := cal.Events()[0].GetProperty(ics.ComponentPropertyDescription)
			Expect(desc.Value).To(Equal("Line one\nLine two"))
		})
	})
})
