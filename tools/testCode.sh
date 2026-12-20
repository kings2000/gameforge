try {
    Invoke-RestMethod -Uri "http://localhost:8080/api/builds/nonexistent-id"
}
catch {
    $_.Exception.Response.StatusCode
}