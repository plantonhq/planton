// Package modulefiles decides which bytes make up a platform IaC module, and
// so what its digest is.
//
// A release packs each module from exactly these files (tools/modulebuild),
// a catalog bundle computes the same digest to say which module a kind's
// proof ran, and a proof backfill computes it for a past commit. All three
// call this package, so the digest a release's module manifest records and
// the digest a proof names agree by construction: one function decides both.
//
// What a module is: the git-tracked files of its directory (a build or plan
// left in a working tree never changes a module), minus documentation (so a
// README edit never moves a digest), plus the repository's LICENSE and NOTICE
// at the archive root (Apache-2.0 section 4(d)).
package modulefiles
