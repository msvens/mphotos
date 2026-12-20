/*
Copyright © 2020 NAME HERE <EMAIL ADDRESS>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package cmd

import (
	"fmt"
	"github.com/msvens/mphotos/internal/config"
	"github.com/msvens/mphotos/internal/dao"
	"github.com/spf13/cobra"
	"path/filepath"
	"strings"
)

// photosCmd represents the photos command
var photosCmd = &cobra.Command{
	Use:   "generate",
	Short: "Regenerate image versions",
	Long: `Regenerates every size version of every photo from its original. Videos keep
their versions (their poster frame is not stored) but get any missing small
versions made from their large ones.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("generate photos crops")
		if err := config.InitConfig(); err != nil {
			fmt.Println(err)
			return
		}
		db, err := dao.NewPGDB()
		if err != nil {
			fmt.Println(err)
			return
		}
		photos, err := db.Photo.List()
		if err != nil {
			fmt.Println(err)
			return
		}
		if err = dao.CreateImageDirs(); err != nil {
			fmt.Println(err)
			return
		}

		numPhotos, numVideoFiles := 0, 0
		for _, photo := range photos {
			// A video's versions come from a poster frame that is discarded after
			// import, so they can't be remade here. Only fill in the small versions
			// it lacks, from its large ones (poster re-extraction is a future
			// enhancement).
			if photo.Kind == dao.KindVideo {
				base := strings.TrimSuffix(photo.FileName, filepath.Ext(photo.FileName))
				made, err := dao.GenerateMissingSmall(base)
				if err != nil {
					fmt.Println(err)
					return
				}
				numVideoFiles += made
				continue
			}
			if err = dao.GenerateImages(photo.FileName); err != nil {
				fmt.Println(err)
				return
			}
			numPhotos++
		}
		fmt.Printf("regenerated %d photos, added %d small video versions\n", numPhotos, numVideoFiles)
	},
}

func init() {
	photoCmd.AddCommand(photosCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// photosCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// photosCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
