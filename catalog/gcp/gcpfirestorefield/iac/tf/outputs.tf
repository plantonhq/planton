# The field's resource name -- the identifier Firestore Admin API calls
# address the field by.
output "name" {
  description = "Fully qualified field resource name"
  value       = google_firestore_field.this.name
}
