Commands
yew adr add -c "[Company Name]" -p "[Project name]" -m "[Message]" - Creates a company, project and adds a adr message 

yew add -c "[Company Name]" -p "[Project name]" -m "[Message]" - Creates a company, project and adds a adr message 

yew add -c "[Company Name]" -d - Creates a company and make it default

yew add -c -p "[Create Project]" - 

yew adr new [title] - Create a new ADR
yew log entry [message] - Add a log entry to a project
yew show logs - D

yew config set company "[C]"  - Separating configuration from content addition is much clearer. config set is the standard pattern.





[Set Default Company]
Full command 
yew config set company "Name" default

short hand 
yew config set -c "Name" -d

[Set Default Projet]
Full command 
yew config set project "Name" default

short hand 
yew config set -p "Name" -d


[Set Default Projet]
Full command 
yew config set project "Name" default

short hand 
yew config set -p "Name" -d

[Add an adr]
Full command 
yew company"Name" project "Name" adr "My adr" - adds adr to default company and default project

short hand 
yew -c -p adr "My adr" 
yew adr "My adr" - adds adr to default company and default project

[Add a company]
Full command 
yew add company "Name" - adds company 
yew add company "Name" default - adds company make it default

short hand 
yew add -c "Name"
yew add -c "Name" -d



