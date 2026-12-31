# Contributing

Prometheus uses GitHub to manage reviews of pull requests. For general
Prometheus contribution guidelines, see the
[Prometheus contributor's guide](https://prometheus.io/docs/guides/contributing/).

* If you find a bug or have a feature request, open a
  [GitHub issue](https://github.com/prometheus/common/issues).

* If you have a trivial fix or improvement, go ahead and create a pull request.

* If you plan to do something more involved, first open a
  [GitHub issue](https://github.com/prometheus/common/issues) (or discuss it on
  the [prometheus-developers mailing list](https://groups.google.com/g/prometheus-developers))
  to align on the approach before opening a pull request. If a discussion starts
  on Slack or another ephemeral channel, summarize the rationale in a linked
  GitHub issue so it stays part of the project record.

* Relevant coding style guidelines are the [Go Code Review
  Comments](https://go.dev/wiki/CodeReviewComments)
  and the _Formatting and style_ section of Peter Bourgon's [Go: Best
  Practices for Production
  Environments](https://peter.bourgon.org/go-in-production/#formatting-and-style).

* Run `make style` and `make test` locally before opening a pull request
  (`make test` also checks license headers and runs `golangci-lint` using
  [`.golangci.yml`](.golangci.yml)).

* Sign off your commits (`git commit -s`) to certify the
  [Developer Certificate of Origin (DCO)](https://developercertificate.org/).
