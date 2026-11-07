# List pagination

Activity and administration lists use the same numbered request parameters:

- `page`: one-based page number, default 1, maximum 100,000.
- `per_page`: rows per page, default 20, maximum 100.
- `q`: optional search text, trimmed by the service. Searchable lists use this shared name; delivery receipts expose their specific owner/status filters instead.
- Domain filters, such as `sport`, retain their explicit typed fields.

`models.PageRequest`, `models.ListParams` and `models.Pagination` define the HTTP contract. The same request passes through the handler, service and repository. Services normalize and validate requests; repositories apply owner and domain filters before both counting and selecting a bounded page. Ordinary persistence uses Ent.

Numbered responses embed the same metadata alongside their resource collection:

```json
{
  "activities": [],
  "page": 2,
  "per_page": 20,
  "total": 43,
  "total_pages": 3
}
```

Empty and out-of-range pages return an empty array with the requested page and the filtered total. An empty result has zero total pages. Activities sort by start time descending, with untimed activities last and ID as the stable tie-breaker. Search applies to resolved titles or an exact activity ID. Deleted activities and other owners' history are excluded from both rows and counts.

The browser uses Move's shared Pagination component and URL-backed list filter/navigation helper. Selecting a sport or applying search resets to page one; page links preserve filters and page size. Browser Back/Forward restores the selected page. Lists replace the displayed page rather than appending rows. No intersection observer fetches subsequent activity pages.

Existing segment/upload cursor contracts continue using the shared cursor codec and numbered browser controls; fixed-window analysis pages retain their domain contracts. This change introduces one shared numbered contract for ordinary activity/admin lists without rewriting unrelated analysis APIs.
