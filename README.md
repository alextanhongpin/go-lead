# go-postgres-template

```
GOPRIVATE=github.com/alextanhongpin/go-postgres-template gonew github.com/alextanhongpin/go-postgres-template github.com/alextanhongpin/<your-template>
```

To pull changes from template repository:

```
git remote add template https://github.com/alextanhongpin/go-postgres-template.git
git fetch --all
git merge template/main --allow-unrelated-histories

or

git reset --hard template/main # Do a full reset.
```
