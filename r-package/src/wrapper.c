#include <R.h>
#include <Rinternals.h>
#include <R_ext/Rdynload.h>
#include <R_ext/Visibility.h>

typedef char *(*operation_fn)(char *);
typedef void (*free_fn)(char *);

struct owned_result { char *text; free_fn release; };

static SEXP copy_result(void *data) {
    struct owned_result *result = (struct owned_result *) data;
    return Rf_ScalarString(Rf_mkCharCE(result->text, CE_UTF8));
}

static void release_result(void *data, Rboolean jump) {
    (void) jump;
    struct owned_result *result = (struct owned_result *) data;
    result->release(result->text);
}

static SEXP jacquard_call(SEXP address, SEXP free_address, SEXP input) {
    if (TYPEOF(address) != EXTPTRSXP || TYPEOF(free_address) != EXTPTRSXP ||
        TYPEOF(input) != STRSXP || XLENGTH(input) != 1 || STRING_ELT(input, 0) == NA_STRING)
        Rf_error("invalid Jacquard native call");
    operation_fn operation = (operation_fn) R_ExternalPtrAddrFn(address);
    free_fn release = (free_fn) R_ExternalPtrAddrFn(free_address);
    if (!operation || !release) Rf_error("Jacquard native symbol is unavailable");
    char *result = operation((char *) Rf_translateCharUTF8(STRING_ELT(input, 0)));
    if (!result) Rf_error("Jacquard returned a NULL result");
    struct owned_result owned = { result, release };
    return R_UnwindProtect(copy_result, &owned, release_result, &owned, NULL);
}

static const R_CallMethodDef methods[] = {
    {"jacquard_call", (DL_FUNC) &jacquard_call, 3},
    {NULL, NULL, 0}
};

void attribute_visible R_init_jacquard(DllInfo *info) {
    R_registerRoutines(info, NULL, methods, NULL, NULL);
    R_useDynamicSymbols(info, FALSE);
    R_forceSymbols(info, TRUE);
}
