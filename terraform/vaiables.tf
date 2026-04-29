variable "aws_region" {
  default = "eu-central-1"
}
variable "ami_id" {
  description = "Amazon Linux 2 AMI ID"
  default     = "ami-03ab8fa097a1c6b94"   # eu-central-1
}
variable "instance_type" {
  default = "t3.micro"
}
variable "key_name" {
  description = "SSH key pair name"
}