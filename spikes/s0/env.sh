# Settings for build.sh: which function bodies are cut, and which structs keep every field.
export STUB='\.Run$|\.run$|\.run_[A-Za-z0-9]+$'
export KEEP='^(Command|CommandStep|CommandStepKey|CommandList|AnimFrame|s0[A-Za-z]*)$'
