; ============================================================================
;  Aint Desktop version — THE single source of truth.
;
;  Bump the version here and only here; all build/packaging tooling reads it:
;    * installer.iss   (Inno Setup, via #include)
;    * build-deb.sh    (extracts it with sed, injects it into the Debian control)
;    * build-dmg.sh    (names the .dmg)
;    * the Debian package (Version field, filled in by build-deb.sh)
;    * the release workflow (GitHub release tag/name)
; ============================================================================
#define MyAppVersion "0.1.1"
